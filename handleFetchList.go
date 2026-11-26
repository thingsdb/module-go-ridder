package main

import (
	"fmt"
	"net/url"

	thingsdb "github.com/thingsdb/go-thingsdb"
	timod "github.com/thingsdb/go-timod/v2"
)

const DefaultPageSize = "25"

func onTiError(pid uint16, err error) {
	if terr, ok := err.(*thingsdb.TiError); ok {
		timod.WriteEx(
			pid,
			timod.Ex(terr.Code()),
			terr.Error())
		return
	}
	timod.WriteEx(
		pid,
		timod.ExBadData,
		fmt.Sprintf("Unexpected error: %s", err))
}

func handleFetchList(pid uint16, listReq *request) {

	if listReq.Name == nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			"Error: missing `name` in request")
		return
	}

	args := []any{&listReq.Name}
	var list List
	if err := conn.RunInto(*cfg.SchemaScope, GetListProcedure, args, &list); err != nil {
		onTiError(pid, err)
		return
	}

	list.Name = *listReq.Name
	params := url.Values{}

	reqURL, err := url.Parse(*cfg.RidderBaseUrl + list.Path)
	if err != nil {
		timod.WriteEx(
			pid,
			timod.ExBadData,
			fmt.Sprintf("Error: Failed to parse URL (%s)", err))
		return
	}

	for _, param := range list.Params {
		params.Set(param[0], param[1])
	}
	for _, param := range listReq.Params {
		params.Set(param[0], param[1])
	}
	if !params.Has("size") {
		params.Set("size", DefaultPageSize)
	}
	reqURL.RawQuery = params.Encode()

	go func(list *List) {
		list.Process(reqURL)
	}(&list)

	timod.WriteResponseNil(pid)
}
