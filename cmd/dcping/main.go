package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/text/encoding/htmlindex"

	dc "github.com/DCNF/dcping"
	"github.com/DCNF/dcping/adc"
	"github.com/DCNF/dcping/hublist"
	"github.com/DCNF/dcping/nmdc"
	"github.com/DCNF/dcping/version"
)

var exitCode int

func main() {
	if err := Root.Execute(); err != nil {
		os.Exit(1)
	}
	os.Exit(exitCode)
}

var Root = &cobra.Command{
	Use: "dcping <command>",
}

func init() {
	versionCmd := &cobra.Command{
		Use: "version",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Version:\t%s\nGo runtime:\t%s\n",
				version.Version, runtime.Version(),
			)
			if version.Commit != "" {
				fmt.Printf("Commit:\t%s\n", version.Commit)
			}
			if version.Date != "" {
				fmt.Printf("Build date:\t%s\n", version.Date)
			}
		},
	}
	Root.AddCommand(versionCmd)

	addrsCmd := &cobra.Command{
		Use:   "addrs hublist.xml.bz",
		Short: "read hub addresses from the file and prints them",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 1 {
				return errors.New("expected file name")
			}
			f, err := os.Open(args[0])
			if err != nil {
				return err
			}
			defer f.Close()

			list, err := hublist.DecodeBZip2(f)
			if err != nil {
				return err
			}
			log.Println(len(list), "hubs")
			for _, h := range list {
				fmt.Print(h.Address + " ")
			}
			fmt.Println()
			return nil
		},
	}
	Root.AddCommand(addrsCmd)

	probeCmd := &cobra.Command{
		Use:   "probe host[:port] [...]",
		Short: "detects DC protocol used by the host",
	}
	probeDebug := probeCmd.Flags().Bool("debug", false, "print protocol messages to stderr")
	probeTimeout := probeCmd.Flags().DurationP("timeout", "t", time.Second*3, "probe timeout")
	probeCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errors.New("expected at least one address")
		}
		cmd.SilenceUsage = true

		rctx := context.Background()
		dc.Debug = *probeDebug

		probeOne := func(addr string) error {
			ctx, cancel := context.WithTimeout(rctx, *probeTimeout)
			defer cancel()

			u, err := dc.Probe(ctx, addr)
			if err != nil {
				log.Println(err)
				fmt.Printf("%s - error\n", addr)
				return err
			}
			fmt.Printf("%s\n", u)
			return nil
		}

		var last error
		for _, addr := range args {
			if err := probeOne(addr); err != nil {
				last = err
			}
		}
		return last
	}
	Root.AddCommand(probeCmd)

	pingCmd := &cobra.Command{
		Use:   "ping [proto://]host[:port] [...]",
		Short: "pings the hub and returns its stats",
	}
	pingOut := pingCmd.Flags().String("out", "json", "output format (json, xml or xml-line)")
	pingUsers := pingCmd.Flags().Bool("users", false, "return user list as well")
	pingDebug := pingCmd.Flags().Bool("debug", false, "print protocol messages to stderr")
	pingPretty := pingCmd.Flags().Bool("pretty", false, "pretty-print an output")
	pingNum := pingCmd.Flags().IntP("num", "n", runtime.NumCPU()*2, "number of parallel pings")
	pingTimeout := pingCmd.Flags().DurationP("timeout", "t", time.Second*5, "ping timeout")
	pingFallbackEnc := pingCmd.Flags().StringP("encoding", "e", "", "fallback encoding (e.g. cp1251)")
	pingName := pingCmd.Flags().String("name", "", "name of the pinger")
	pingShare := pingCmd.Flags().Uint64("share", 0, "declared share size (in bytes)")
	pingShareFiles := pingCmd.Flags().Int("files", 0, "declared share files")
	pingSlots := pingCmd.Flags().Int("slots", 0, "declared slots")
	pingHubs := pingCmd.Flags().Int("hubs", 0, "declared hub count")
	Root.AddCommand(pingCmd)
	pingCmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) == 0 {
			return errors.New("expected at least one address")
		}
		exitCode = 0
		if name := *pingFallbackEnc; name != "" {
			enc, err := htmlindex.Get(name)
			if err != nil {
				return errors.New("invalid encoding name in --encoding parameter; try the full name (e.g. cp1251)")
			}
			nmdc.DefaultFallbackEncoding = enc
		}
		cmd.SilenceUsage = true

		var (
			mu    sync.Mutex
			w     io.Writer = os.Stdout
			enc   func(any) error
			flush func() error
		)
		switch *pingOut {
		case "json", "":
			e := json.NewEncoder(w)
			if *pingPretty {
				e.SetIndent("", "\t")
			}
			enc = e.Encode
		case "xml", "xml-line":
			e := hublist.NewXMLWriter(w)
			if *pingName != "" {
				e.SetHublistName(*pingName)
			}
			if *pingOut == "xml-line" {
				e.Headers(false)
			}
			enc = func(o any) error {
				return e.WriteHub(o.(hublist.Hub))
			}
			flush = e.Close
		default:
			return fmt.Errorf("unsupported format: %q", *pingOut)
		}
		cenc := enc
		enc = func(o any) error {
			mu.Lock()
			defer mu.Unlock()
			return cenc(o)
		}
		nmdc.Debug = *pingDebug
		adc.Debug = *pingDebug
		dc.Debug = *pingDebug

		rctx := context.Background()

		conf := &dc.PingConfig{
			Name:       *pingName,
			ShareSize:  *pingShare,
			ShareFiles: *pingShareFiles,
			Slots:      *pingSlots,
			Hubs:       *pingHubs,
		}

		summary := &pingSummary{}

		pingOne := func(addr string) {
			ctx, cancel := context.WithTimeout(rctx, *pingTimeout)
			defer cancel()

			info, err := dc.Ping(ctx, addr, conf)
			if info != nil && !*pingUsers {
				info.UserList = nil
			}
			res := classifyPingErr(err)
			if err != nil && res.class != classOffline {
				log.Println(err)
			}
			switch *pingOut {
			case "json", "":
				if info == nil {
					if werr := enc(struct {
						Addr    []string `json:"addr"`
						Status  string   `json:"status,omitempty"`
						ErrCode int      `json:"errcode,omitempty"`
					}{
						Addr:    []string{addr},
						Status:  res.jsonStatus(),
						ErrCode: res.errCode,
					}); werr != nil {
						summary.recordWrite(werr)
					}
					break
				}
				if werr := enc(struct {
					dc.HubInfo
					Status  string `json:"status,omitempty"`
					ErrCode int    `json:"errcode,omitempty"`
				}{
					HubInfo: *info,
					Status:  res.jsonStatus(),
					ErrCode: res.errCode,
				}); werr != nil {
					summary.recordWrite(werr)
				}
			case "xml", "xml-line":
				var out hublist.Hub
				if info != nil {
					out = hublist.Hub{
						Name:        info.Name,
						Address:     info.Addr[0],
						Description: info.Desc,
						Email:       info.Email,
						Encoding:    info.Enc,
						Icon:        info.Icon,
						Website:     info.Website,
						Users:       info.Users,
						Shared:      hublist.Size(info.Share),
						KeyPrints:   info.KeyPrints,
					}
					// output encoding in the legacy format
					if strings.HasPrefix(out.Encoding, "windows-") {
						out.Encoding = "cp" + strings.TrimPrefix(out.Encoding, "windows-")
					}
					out.Encoding = strings.ToUpper(out.Encoding)
					if info.Server != nil {
						out.Software = info.Server.Name
					}
					for _, addr2 := range info.Addr[1:] {
						if !strings.HasPrefix(out.Address, addr2) && !strings.HasPrefix(addr2, out.Address) {
							out.Failover = addr2
							break
						}
					}
				}
				if out.Address == "" {
					out.Address = addr
				}
				out.Status = res.xmlStatus()
				out.ErrCode = res.errCode
				if werr := enc(out); werr != nil {
					summary.recordWrite(werr)
				}
			}
			summary.record(res, err)
		}

		var wg sync.WaitGroup
		jobs := make(chan string, *pingNum)
		for range *pingNum {
			wg.Go(func() {
				for addr := range jobs {
					pingOne(addr)
				}
			})
		}

		for _, addr := range args {
			jobs <- addr
		}
		close(jobs)
		wg.Wait()
		if flush != nil {
			if err := flush(); err != nil {
				summary.recordWrite(err)
			}
		}
		if err := summary.failure(); err != nil {
			return err
		}
		exitCode = summary.exitCode()
		return nil
	}
}

type pingSummary struct {
	mu       sync.Mutex
	hubErr   bool
	hardErr  error
	writeErr error
}

func (s *pingSummary) record(res pingResult, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch res.class {
	case classHubError:
		s.hubErr = true
	case classOffline, classError:
		if s.hardErr == nil {
			s.hardErr = err
		}
	}
}

func (s *pingSummary) recordWrite(err error) {
	if err == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.writeErr == nil {
		s.writeErr = err
	}
}

func (s *pingSummary) exitCode() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return exitCodeFor(s.hubErr, s.hardErr != nil || s.writeErr != nil)
}

func (s *pingSummary) failure() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.hardErr != nil {
		return s.hardErr
	}
	return s.writeErr
}
