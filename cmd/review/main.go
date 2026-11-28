// The review server is a simulator-only UI harness, never a remote device API.
package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"time"

	"networkworkbench/frontend"
	"networkworkbench/internal/bootstrap"
)

func main() {
	address := flag.String("listen", "127.0.0.1:47831", "回环监听地址")
	directory := flag.String("data-dir", "runtime-data/review", "独立模拟审阅数据目录")
	flag.Parse()
	host, _, err := net.SplitHostPort(*address)
	if err != nil || !net.ParseIP(host).IsLoopback() {
		panic("review only binds an explicit loopback IP")
	}
	r, err := bootstrap.Open(*directory, true)
	if err != nil {
		panic(err)
	}
	defer r.Close()
	tokenBytes := make([]byte, 32)
	if _, err = rand.Read(tokenBytes); err != nil {
		panic(err)
	}
	token := hex.EncodeToString(tokenBytes)
	assets, err := fs.Sub(frontend.Assets, "dist")
	if err != nil {
		panic(err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(assets)))
	mux.HandleFunc("/review-token", func(w http.ResponseWriter, req *http.Request) {
		if req.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "forbidden", 403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		fmt.Fprint(w, token)
	})
	allowed := map[string]bool{}
	allowed["ForgetCredentials"] = true
	for _, method := range []string{"OpenTerminal", "AttachTerminal", "ReadTerminal", "WriteTerminal", "ResizeTerminal", "CloseTerminal", "CommandReference", "ReviewConfigs"} {
		allowed[method] = true
	}
	for _, method := range []string{"Device", "Devices", "QueryPage", "ReleaseQuery", "Sessions", "SaveDevice", "SaveConnection", "DeleteDevice", "StoreCredentials", "Connect", "Disconnect", "Collect", "Snapshot", "Snapshots", "SnapshotSource", "Plan", "JobStatus", "CreatePlan", "Execute", "Jobs", "JobEvents", "Cancel", "RunQuery", "ReadCommands", "Platforms", "SimulationFault", "Info", "SerialPorts", "ProbeWithOptions", "ExportBackup", "ImportBackup", "StorageStats", "PreviewMaintenance", "MaintainStorage"} {
		allowed[method] = true
	}
	mux.HandleFunc("/api/", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		fail := func(code int, message string) {
			w.WriteHeader(code)
			json.NewEncoder(w).Encode(map[string]string{"error": message})
		}
		if req.Method != "POST" || req.Header.Get("X-Review-Token") != token {
			fail(403, "forbidden")
			return
		}
		name := strings.TrimPrefix(req.URL.Path, "/api/")
		if !allowed[name] {
			fail(404, "unknown method")
			return
		}
		defer func() {
			if recover() != nil {
				fail(500, "internal error")
			}
		}()
		var args []json.RawMessage
		requestLimit := int64(1 << 20)
		if name == "ReviewConfigs" {
			// 16 configs of 512 KiB plus JSON escaping and metadata. The audit
			// validates decoded field sizes independently of this transport cap.
			requestLimit = 50 << 20
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, requestLimit))
		if err := decoder.Decode(&args); err != nil {
			fail(400, "invalid request")
			return
		}
		method := reflect.ValueOf(r.App).MethodByName(name)
		signature := method.Type()
		if signature.NumIn() != len(args) {
			fail(400, "argument count mismatch")
			return
		}
		values := []reflect.Value{}
		for i, raw := range args {
			value := reflect.New(signature.In(i))
			if err := json.Unmarshal(raw, value.Interface()); err != nil {
				fail(400, "invalid argument")
				return
			}
			values = append(values, value.Elem())
		}
		result := method.Call(values)
		var data any
		errorType := reflect.TypeFor[error]()
		for _, value := range result {
			if value.Type().Implements(errorType) {
				if !value.IsNil() {
					fail(400, value.Interface().(error).Error())
					return
				}
			} else {
				data = value.Interface()
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"result": data})
	})
	server := &http.Server{Addr: *address, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 3 * time.Minute, Handler: http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		if req.Host != *address {
			http.Error(w, "invalid host", 403)
			return
		}
		origin := req.Header.Get("Origin")
		if origin != "" && origin != "http://"+*address {
			http.Error(w, "invalid origin", 403)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Frame-Options", "DENY")
		mux.ServeHTTP(w, req)
	})}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		server.Shutdown(shutdown)
	}()
	fmt.Println("Simulator review: http://" + *address)
	if err = server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		panic(err)
	}
}
