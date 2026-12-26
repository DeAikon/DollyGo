// Package project 负责只读采集目标项目信息：版本、分支、提交、签名配置。
//
// 全程不修改目标项目任何文件。
package project

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/DeAikon/DollyGo/internal/proc"
)

func gradlew(root string) string { return filepath.Join(root, "gradlew") }

func runCmd(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	var buf strings.Builder
	cmd.Stdout = &buf
	cmd.Stderr = &buf
	err := proc.Run(cmd)
	return buf.String(), err
}

// AppModule 描述一个 application 模块及其只读采集信息。
type AppModule struct {
	Path        string // Gradle 路径，如 ":app"、":features:foo"（根模块为 ":"）
	Name        string // 项目名，如 "app"、"foo"（默认前缀与 base APK 文件名来源）
	Dir         string // 项目目录绝对路径
	VersionName string
	VersionCode int
}

// TaskPath 返回模块下某任务的完整名；根模块 ":" 特判避免 "::assembleRelease"。
func (m AppModule) TaskPath(name string) string {
	if m.Path == ":" {
		return ":" + name
	}
	return m.Path + ":" + name
}

// ReleaseApk 返回该模块 release 基础包的预期绝对路径（沿用固定 <name>-release.apk 假设，
// 与旧固定 app-release.apk 一致，不新增 variant/flavor 解析）。
func (m AppModule) ReleaseApk() string {
	return filepath.Join(m.Dir, "build", "outputs", "apk", "release", m.Name+"-release.apk")
}

// ListAppModules 通过 Gradle init script 只读列举所有 application 模块及版本。
// 返回切片可能为空（无 application 模块）但 err 为 nil；Gradle 执行/解析失败返回 err。
func ListAppModules(ctx context.Context, root, initScript string) ([]AppModule, error) {
	out, err := runCmd(ctx, root, gradlew(root),
		"-q", "--no-configuration-cache", "--no-daemon", "-I", initScript, "printAppModules")
	if err != nil {
		return nil, fmt.Errorf("gradle printAppModules failed: %v: %s", err, tail(out, 800))
	}
	var mods []AppModule
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		rest, ok := strings.CutPrefix(line, "APP_MODULE=")
		if !ok {
			continue
		}
		parts := strings.Split(rest, "\t")
		if len(parts) < 3 {
			return nil, fmt.Errorf("cannot parse module line %q", line)
		}
		m := AppModule{Path: parts[0], Name: parts[1], Dir: parts[2]}
		if len(parts) >= 5 {
			m.VersionName = strings.TrimSpace(parts[3])
			m.VersionCode, _ = strconv.Atoi(strings.TrimSpace(parts[4]))
		}
		mods = append(mods, m)
	}
	return mods, nil
}

// CurrentBranch 返回当前分支（git rev-parse --abbrev-ref HEAD）。
func CurrentBranch(ctx context.Context, root string) (string, error) {
	out, err := runCmd(ctx, root, "git", "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("git rev-parse --abbrev-ref HEAD: %v", err)
	}
	return strings.TrimSpace(out), nil
}

// RecentCommits 返回最近 n 条提交（"%h %s"）。
func RecentCommits(ctx context.Context, root string, n int) ([]string, error) {
	out, err := runCmd(ctx, root, "git", "log", fmt.Sprintf("-%d", n), "--pretty=format:%h %s")
	if err != nil {
		return nil, fmt.Errorf("git log: %v", err)
	}
	var res []string
	for _, l := range strings.Split(out, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			res = append(res, l)
		}
	}
	return res, nil
}

func tail(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) <= n {
		return s
	}
	return "..." + s[len(s)-n:]
}
