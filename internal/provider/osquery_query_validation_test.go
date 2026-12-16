package provider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
)

// The combinations Zentral refuses are refused in the plan, before any request.
func TestOsqueryQueryValidation(t *testing.T) {
	server := newOsqueryQueryServer(t)

	step := func(config string, expectError string) resource.TestStep {
		return resource.TestStep{
			Config:      testOlderZentralProviderConfig(server) + config,
			PlanOnly:    true,
			ExpectError: regexp.MustCompile(expectError),
		}
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			step(`
resource "zentral_osquery_query" "test" {
  name                     = "test"
  sql                      = "SELECT 'OK' AS ztl_status;"
  compliance_check_enabled = true
  tag_id                   = 1
}
`, `A\s+query\s+can\s+either\s+be\s+a\s+compliance\s+check\s+or\s+a\s+tag\s+update,\s+not\s+both`),
			step(`
resource "zentral_osquery_query" "test" {
  name                     = "test"
  sql                      = "SELECT 'OK' AS status;"
  compliance_check_enabled = true
}
`, `A\s+compliance\s+check\s+query\s+must\s+contain\s+ztl_status\s+in\s+its\s+SQL`),
			step(`
resource "zentral_osquery_query" "test" {
  name = "test"
  sql  = "SELECT 1;"
  scheduling = {
    pack_id             = 1
    interval            = 60
    log_removed_actions = true
    snapshot_mode       = true
  }
}
`, `log_removed_actions\s+and\s+snapshot_mode\s+are\s+mutually\s+exclusive`),
			step(`
resource "zentral_osquery_query" "test" {
  name                     = "test"
  sql                      = "SELECT 'OK' AS ztl_status;"
  compliance_check_enabled = true
  scheduling = {
    pack_id  = 1
    interval = 60
  }
}
`, `A\s+compliance\s+check\s+query\s+can\s+only\s+be\s+scheduled\s+in\s+snapshot\s+mode`),
			step(`
resource "zentral_osquery_query" "test" {
  name   = "test"
  sql    = "SELECT 1;"
  tag_id = 1
  scheduling = {
    pack_id       = 1
    interval      = 60
    snapshot_mode = false
  }
}
`, `A\s+tag\s+update\s+query\s+can\s+only\s+be\s+scheduled\s+in\s+snapshot\s+mode`),
		},
	})
}

// log_removed_actions left out of the configuration follows snapshot_mode.
func TestOsqueryQueryLogRemovedActionsDefault(t *testing.T) {
	server := newOsqueryQueryServer(t)
	resourceName := "zentral_osquery_query.test"

	config := func(snapshotMode string) string {
		return testOlderZentralProviderConfig(server) + fmt.Sprintf(`
resource "zentral_osquery_query" "test" {
  name = "test"
  sql  = "SELECT 1;"
  scheduling = {
    pack_id  = 1
    interval = 60
    %s
  }
}
`, snapshotMode)
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config("snapshot_mode = true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "scheduling.snapshot_mode", "true"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.log_removed_actions", "false"),
				),
			},
			{
				Config: config(""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "scheduling.snapshot_mode", "false"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.log_removed_actions", "true"),
				),
			},
			{
				Config: config("snapshot_mode = true"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "scheduling.snapshot_mode", "true"),
					resource.TestCheckResourceAttr(resourceName, "scheduling.log_removed_actions", "false"),
				),
			},
		},
	})
}

// newOsqueryQueryServer answers the Osquery query endpoints with what it was sent, and refuses
// what Zentral refuses about the scheduling: log_removed_actions in snapshot mode, and a compliance
// check or a tag update on a query whose current scheduling, not the requested one, is in diff mode.
func newOsqueryQueryServer(t *testing.T) *httptest.Server {
	var mu sync.Mutex
	queries := map[int]map[string]any{}
	nextID := 1

	const basePath = "/api/osquery/queries/"

	write := func(w http.ResponseWriter, status int, body any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		if body != nil {
			_ = json.NewEncoder(w).Encode(body)
		}
	}
	read := func(r *http.Request, id int, version int, current map[string]any) (map[string]any, error) {
		var query map[string]any
		if err := json.NewDecoder(r.Body).Decode(&query); err != nil {
			return nil, err
		}
		if scheduling, ok := query["scheduling"].(map[string]any); ok {
			if scheduling["snapshot_mode"] == true && scheduling["log_removed_actions"] == true {
				return nil, fmt.Errorf("'log_removed_actions' and 'snapshot_mode' are mutually exclusive")
			}
		}
		if query["compliance_check_enabled"] == true || query["tag"] != nil {
			if scheduling, ok := current["scheduling"].(map[string]any); ok && scheduling["snapshot_mode"] != true {
				return nil, fmt.Errorf("query scheduled in diff mode")
			}
		}
		query["id"] = id
		query["version"] = version
		query["compliance_check_id"] = nil
		if query["compliance_check_enabled"] == true {
			query["compliance_check_id"] = id
		}
		query["created_at"] = "2026-12-16T10:00:00.000000"
		query["updated_at"] = "2026-12-16T10:00:00.000000"
		return query, nil
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()

		if !strings.HasPrefix(r.URL.Path, basePath) {
			write(w, http.StatusNotFound, map[string]string{"detail": "Not found."})
			return
		}
		idPart := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, basePath), "/")

		if idPart == "" {
			if r.Method != http.MethodPost {
				write(w, http.StatusMethodNotAllowed, nil)
				return
			}
			query, err := read(r, nextID, 1, nil)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]string{"detail": err.Error()})
				return
			}
			queries[nextID] = query
			nextID++
			write(w, http.StatusCreated, query)
			return
		}

		id, err := strconv.Atoi(idPart)
		query, found := queries[id]
		if err != nil || !found {
			write(w, http.StatusNotFound, map[string]string{"detail": "Not found."})
			return
		}
		switch r.Method {
		case http.MethodGet:
			write(w, http.StatusOK, query)
		case http.MethodPut:
			updated, err := read(r, id, query["version"].(int), query)
			if err != nil {
				write(w, http.StatusBadRequest, map[string]string{"detail": err.Error()})
				return
			}
			queries[id] = updated
			write(w, http.StatusOK, updated)
		case http.MethodDelete:
			delete(queries, id)
			write(w, http.StatusNoContent, nil)
		default:
			write(w, http.StatusMethodNotAllowed, nil)
		}
	}))
	t.Cleanup(server.Close)
	return server
}
