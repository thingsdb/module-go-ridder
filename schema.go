package main

import (
	"fmt"
	"strings"

	thingsdb "github.com/thingsdb/go-thingsdb"
	"github.com/vmihailenco/msgpack/v5"
)

const SchemaVersion = 1

const SanityCheckProcedure = "sanity_check"
const GetListProcedure = "get_list"
const UnlockProcedure = "unlock"

func setupCollection(schemaScope string) error {
	_, err := conn.QueryRaw(schemaScope, strings.ReplaceAll(`
		commit("Setup schema collection for the Ridder module");

		set_type('List', {
			description: 'str?',
			path: 'str',
			params: '[]',
			timeout: 'int<1:1800:120>',
			on_item: 'str?',
			on_complete: 'str?',
			on_error: 'str?',
			scope: 'str?',
		}, HID);

		set_type('_List', {
			description: 'str?',
			path: 'str',
			params: '[]',
			timeout: 'int<1:1800:120>',
			on_item: 'str?',
			on_complete: 'str?',
			on_error: 'str?',
			scope: |this| this.scope || .scope,
		}, HID | WPO);

		set_type('Schema', {
			schema_version: 'pint(ro)',
			version: 'pint',
			lock: 'task',
			scope: 'str',
			list_handlers: 'dict<str:List>',
		}, HID);

		.to_type('Schema');

		new_procedure('sanity_check', |schema_version| {
			"Perform a sanity check.";
			assert(
				type(root()) == 'Schema',
				$Invalid collection root: expected type "Schema", but got "{type(root())}"$
			);
			assert(
				.get('schema_version') == schema_version,
				$Unsupported schema_version: expected {schema_version}, but found {.get('schema_version')}$
			);
			nil;
		});

		new_procedure('get_list', |name| {
			"Lock the API, and return the list handler. Use unlock when finished.";
			if (.lock) {
				raise(operation_err('Ridder API is locked, another task is running'));
			};
			handler = .list_handlers.get(
				name,
				raise(lookup_err($Error: list handler '{name}' not found$))
			);
			future(|timeout| {
				.lock = task(datetime().move('seconds', timeout), ||nil);
			}, [handler.timeout]);

			handler.wrap('_List');
		});

		new_procedure('unlock', ||.lock.del());

		'DONE';
	`, "$", "`"), nil)
	return err
}

func ensureCollection(schemaScope string) error {
	if conn == nil {
		return fmt.Errorf("no thingsdb connection")
	}

	collectionName, err := thingsdb.CnScope(schemaScope)
	if err != nil {
		return err
	}

	vars := map[string]any{
		"name": collectionName,
	}

	var hasCollection bool
	res, err := conn.QueryRaw("/t", `
		has_collection(name);
	`, vars)
	if err != nil {
		return err
	}
	if err := msgpack.Unmarshal(res, &hasCollection); err != nil {
		return err
	}

	if !hasCollection {
		_, err := conn.QueryRaw("/t", `
			try(commit("Add schema collection for the Ridder module"));
			new_collection(name);
			set_history('//' + name, true);
		`, vars)
		if err != nil {
			return err
		}
		return setupCollection(schemaScope)
	}

	_, err = conn.RunRaw(schemaScope, SanityCheckProcedure, []any{SchemaVersion})
	return err
}
