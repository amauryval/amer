//go:build authdemo

package amer_test

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/amauryval/amer"
	"github.com/amauryval/amer/internal/jobs"
)

type jobRun struct {
	State string `json:"state"`
	Error string `json:"error"`
}

type jobsListing struct {
	Jobs []struct {
		Name string   `json:"name"`
		Runs []jobRun `json:"runs"`
	} `json:"jobs"`
}

func answers(base string) bool {
	resp, err := http.Get(base + "/api/version")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func runsOfJob(base string, client *http.Client, name string) []jobRun {
	resp, err := client.Get(base + "/api/jobs")
	if err != nil {
		return nil
	}
	defer func() { _ = resp.Body.Close() }()
	var listing jobsListing
	if err := json.NewDecoder(resp.Body).Decode(&listing); err != nil {
		return nil
	}
	var runs []jobRun
	for _, job := range listing.Jobs {
		if job.Name == name {
			runs = append(runs, job.Runs...)
		}
	}
	return runs
}

func restoreStates(base string, client *http.Client) []string {
	var states []string
	for _, run := range runsOfJob(base, client, jobs.RestoreJob) {
		states = append(states, run.State)
	}
	return states
}

func Test_App_Run_archives(t *testing.T) {
	options := setupOptions(t)
	options.Auth = amer.Auth{Demo: true}
	app, logs := setupApp(t, options)
	base, stop := startApp(t, app, logs)
	admin := setupDemoAs(t, base, "demo-admin")
	setupItem(t, base, admin, `{"title":"a"}`)
	name := askArchive(t, base, admin)
	setupItem(t, base, admin, `{"title":"b"}`)

	status, _ := call(t, admin, http.MethodPost, base+"/api/archives/"+name+"/restore", "", "")
	require.Equal(t, http.StatusNoContent, status)
	port := strings.TrimPrefix(base, "http://")
	waitFor(t, func() bool { return strings.Count(logs.String(), "address="+port+" ") == 2 })
	waitFor(t, func() bool { return answers(base) })
	admin = setupDemoAs(t, base, "demo-admin")

	assert.Equal(t, []string{"a"}, titlesOf(t, app))
	var reasons []string
	for _, archive := range archivesListed(base, admin) {
		reasons = append(reasons, archive.Reason)
	}
	assert.Contains(t, reasons, "restore")
	assert.Contains(t, restoreStates(base, admin), "done")
	require.NoError(t, stop())
}
