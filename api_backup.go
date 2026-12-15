package main

import (
	"os"
	"path/filepath"
	"sort"
	"time"

	"viralmind/internal/backup"
	"viralmind/internal/store/sqlite"
)

func (a *App) BackupCreate(destination string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	max, err := sqlite.LatestSchemaVersion()
	if err != nil {
		return a.apiFail("BackupCreate", err)
	}
	_ = max
	v, err := backup.Create(ctx, a.runtime.DB, a.runtime.Paths, destination, "1.3.1")
	if err != nil {
		return a.apiFail("BackupCreate", err)
	}
	return apiOK(v)
}

func (a *App) BackupInspect(path string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	max, err := sqlite.LatestSchemaVersion()
	if err != nil {
		return a.apiFail("BackupInspect", err)
	}
	v, err := backup.Validate(ctx, a.runtime.Paths, path, max)
	if err != nil {
		return a.apiFail("BackupInspect", err)
	}
	return apiOK(v)
}

func (a *App) BackupPrepareRestore(path string) APIResult {
	ctx, cancel := a.requestContext()
	defer cancel()
	max, err := sqlite.LatestSchemaVersion()
	if err != nil {
		return a.apiFail("BackupPrepareRestore", err)
	}
	v, err := backup.PrepareRestore(ctx, a.runtime.Paths, path, max)
	if err != nil {
		return a.apiFail("BackupPrepareRestore", err)
	}
	return apiOK(v)
}

func (a *App) BackupPending() APIResult {
	return apiOK(map[string]any{"pending": backup.PendingRestore(a.runtime.Paths)})
}

type backupFileView struct {
	Path    string `json:"path"`
	Size    int64  `json:"size"`
	ModTime string `json:"modifiedAt"`
}

func (a *App) BackupList() APIResult {
	entries, err := os.ReadDir(a.runtime.Paths.Backups)
	if err != nil {
		return a.apiFail("BackupList", err)
	}
	out := []backupFileView{}
	for _, e := range entries {
		if e.IsDir() || filepath.Ext(e.Name()) != ".zip" {
			continue
		}
		info, ierr := e.Info()
		if ierr != nil {
			continue
		}
		out = append(out, backupFileView{Path: filepath.Join(a.runtime.Paths.Backups, e.Name()), Size: info.Size(), ModTime: info.ModTime().UTC().Format(time.RFC3339)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModTime > out[j].ModTime })
	return apiOK(out)
}
