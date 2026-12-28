package amer_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_App_Run_maxFileSize(t *testing.T) {
	options := setupNewOptions(t)
	options.MaxFileSize = -1
	app, _ := setupApp(t, options)

	err := app.Run(t.Context())

	assert.ErrorContains(t, err, "MaxFileSize -1")
}

func Test_App_Files_limit(t *testing.T) {
	options := setupNewOptions(t)
	options.MaxFileSize = 1
	app, logs := setupApp(t, options)
	base, _ := startApp(t, app, logs)
	admin := setupAdmin(t, base)

	status, body := call(t, admin, http.MethodPost, base+"/api/files?name=a.png", "", strings.Repeat("a", 1<<20+1))

	assert.Equal(t, http.StatusRequestEntityTooLarge, status)
	assert.JSONEq(t, `{"code":"too_large"}`, body)
}
