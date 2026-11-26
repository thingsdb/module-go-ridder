package main

import (
	"errors"
	"log"
	"sync"
	"time"

	thingsdb "github.com/thingsdb/go-thingsdb"
	timod "github.com/thingsdb/go-timod/v2"
	"github.com/vmihailenco/msgpack/v5"
)

var (
	conn *thingsdb.Conn
	cfg  config
	mux  sync.RWMutex
)

const DefaultThingsdbPort uint16 = 9200
const DefaultThingsdbTimeout uint16 = 10
const DefaultSchemaScope string = "//ridder_schema"

type request struct {
	Type *string `msgpack:"type"`

	// Arguments for type `get`
	Path *string `msgpack:"path"`

	// Arguments for type `list`
	Name *string `msgpack:"name"`

	// Arguments for both type `list` and `get`
	Params [][2]string `msgpack:"params"`
}

func ptr[T any](v T) *T {
	return &v
}

func onConfError(err error) {
	if conn != nil {
		conn.Close()
		conn = nil
	}
	timod.WriteConfErr(err)
}

func handleConf() {
	mux.Lock()
	defer mux.Unlock()

	if err := cfg.ensure(); err != nil {
		timod.WriteConfErr(err)
		return
	}

	if conn != nil {
		conn.Close()
	}

	if cfg.ThingsdbToken != nil {
		conn = thingsdb.NewConn("localhost", *cfg.ThingsdbPort, nil)
		conn.DefaultTimeout = time.Duration(*cfg.ThingsdbTimeout) * time.Second

		if err := conn.Connect(); err != nil {
			onConfError(err)
			return
		}

		if err := conn.AuthToken(*cfg.ThingsdbToken); err != nil {
			onConfError(err)
			return
		}

		if err := ensureCollection(*cfg.SchemaScope); err != nil {
			onConfError(err)
			return
		}
	}

	timod.WriteConfOk()
}

func onModuleReq(pkg *timod.Pkg) {
	mux.RLock()
	defer mux.RUnlock()

	if err := cfg.ensure(); err != nil {
		timod.WriteEx(
			pkg.Pid,
			timod.ExCancelled,
			err.Error())
		return
	}

	var req request
	if err := msgpack.Unmarshal(pkg.Data, &req); err != nil {
		timod.WriteEx(
			pkg.Pid,
			timod.ExCancelled,
			"Invalid module request. Please review the module documentation")
		return
	}

	if *req.Type == "GET" {
		handleGet(pkg.Pid, &req)
		return
	}

	if *req.Type == "FETCH_LIST" {
		if conn == nil {
			timod.WriteEx(
				pkg.Pid,
				timod.ExCancelled,
				"No connection, make sure you used set_module_conf() and configured the module with a `thingsdb_token`")
			return
		}

		handleFetchList(pkg.Pid, &req)
		return
	}

	timod.WriteEx(
		pkg.Pid,
		timod.ExCancelled,
		"Invalid request type. Expection 'GET' or 'FETCH_LIST'.")
}

func handler(buf *timod.Buffer, quit chan bool) {
	for {
		select {
		case pkg := <-buf.PkgCh:
			switch timod.Proto(pkg.Tp) {
			case timod.ProtoModuleConf:

				err := msgpack.Unmarshal(pkg.Data, &cfg)
				if err == nil {
					handleConf()
				} else {
					timod.WriteConfErr(errors.New("missing or invalid configuration"))
				}

			case timod.ProtoModuleReq:
				onModuleReq(pkg)

			default:
				log.Printf("Error: Unexpected package type: %d", pkg.Tp)
			}
		case err := <-buf.ErrCh:
			// In case of an error you probably want to quit the module.
			// ThingsDB will try to restart the module a few times if this
			// happens.
			log.Printf("Error: %s", err)
			quit <- true
		}
	}
}

func main() {
	// Starts the module
	timod.StartModule("thingsdb", handler)

	if conn != nil {
		conn.Close()
	}
}
