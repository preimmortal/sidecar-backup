package sidecarbackup

import (
	"fmt"
	"os/exec"
	"strings"

	log "github.com/sirupsen/logrus"
)

type Sql struct {
	Name    string `yaml:"name"`
	Source  string `yaml:"source"`
	Dest    string `yaml:"dest"`
	Options string `yaml:"options"`
	Enable  bool   `yaml:"enable"`
}

func (job Sql) GetName() string {
	return job.Name
}

func (job Sql) Enabled() bool {
	return job.Enable
}

// SQLite parses the .backup argument itself, with C-style escapes inside
// double quotes. Keep the whole destination in one argument on one line.
var sqlitePathEscaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`)

func (job Sql) Execute(verbose bool) error {
	log.Infof("    %v -- executing sql job", job.Name)

	var err error
	var srcCmd *exec.Cmd

	if !existsCommand(job.Source) {
		log.Warnf("    %v -- source does not exist - %v", job.Name, job.Source)
		return fmt.Errorf("source does not exist")
	}
	// SQLite accepts an empty filename as a temporary database.
	if job.Dest == "" {
		return fmt.Errorf("backup destination is empty")
	}
	if err = removeCommand(job.Dest); err != nil {
		log.Infof("    %v -- error removing dest file %v - %v", job.Name, job.Dest, err)
	}

	log.Infof("    %v -- starting backup from %v to %v", job.Name, job.Source, job.Dest)
	command := "sqlite3"
	args := []string{job.Source, `.backup "` + sqlitePathEscaper.Replace(job.Dest) + `"`}
	srcCmd = execCommand(command, args...)
	if err = srcCmd.Start(); err != nil {
		log.Errorf("    %v -- could not start the src command - %v", job.Name, err)
		return err
	}

	if err = srcCmd.Wait(); err != nil {
		log.Warnf("    %v -- sqlite3 backup failed - %v", job.Name, err)
		return err
	}

	log.Infof("    %v -- complete", job.Name)

	return nil
}
