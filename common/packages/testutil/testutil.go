// Copyright 2022-2025 The sacloud/packages-go Authors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package testutil

import (
	"context"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

var r = rand.New(rand.NewSource(time.Now().UnixNano())) //nolint: gosec

const (
	// CharSetAlphaNum アルファベット(小文字)+数値
	CharSetAlphaNum = "abcdefghijklmnopqrstuvwxyz012346789"

	// CharSetAlpha アルファベット(小文字)
	CharSetAlpha = "abcdefghijklmnopqrstuvwxyz"

	// CharSetNumber 数値
	CharSetNumber = "012346789"
)

// Random ランダムな文字列を生成して返す
func Random(strlen int, charSet string) string {
	return RandomName("", strlen, charSet)
}

// RandomName ランダムな文字列を生成して返す
func RandomName(prefix string, strlen int, charSet string) string {
	result := make([]byte, strlen)
	for i := range strlen {
		result[i] = charSet[r.Intn(len(charSet))]
	}
	return prefix + string(result)
}

// IsAccTest TESTACC環境変数が指定されているか
func IsAccTest() bool {
	return os.Getenv("TESTACC") != ""
}

// TestT テストのライフサイクルを管理するためのインターフェース.
//
// 通常は*testing.Tを実装として利用する
type TestT interface {
	Log(args ...any)
	Logf(format string, args ...any)
	Error(args ...any)
	Errorf(format string, args ...any)
	FailNow()
	Fatal(args ...any)
	Skip(args ...any)
	Skipf(format string, args ...any)
	Name() string
	Parallel()
}

// PreCheckEnvsFunc 指定の環境変数が指定されていなかった場合にテストをスキップするためのFuncを返す
func PreCheckEnvsFunc(envs ...string) func(TestT) {
	return func(t TestT) {
		for _, env := range envs {
			v := os.Getenv(env)
			if v == "" {
				t.Skipf("environment variable %q is not set. skip", env)
			}
		}
	}
}

// PreCheckAuthEnvs 認証に必要な環境変数が揃っていない場合にテストをスキップする
func PreCheckAuthEnvs(t TestT) {
	accessToken := os.Getenv("SAKURA_ACCESS_TOKEN") != "" && os.Getenv("SAKURA_ACCESS_TOKEN_SECRET") != ""
	servicePrincipal := os.Getenv("SAKURA_SERVICE_PRINCIPAL_ID") != "" &&
		os.Getenv("SAKURA_SERVICE_PRINCIPAL_KEY_KID") != "" &&
		(os.Getenv("SAKURA_PRIVATE_KEY") != "" || os.Getenv("SAKURA_PRIVATE_KEY_PATH") != "")
	if !accessToken && !servicePrincipal {
		t.Skip("set SAKURA_ACCESS_TOKEN and SAKURA_ACCESS_TOKEN_SECRET, or SAKURA_SERVICE_PRINCIPAL_ID, SAKURA_SERVICE_PRINCIPAL_KEY_KID, and SAKURA_PRIVATE_KEY or SAKURA_PRIVATE_KEY_PATH")
	}
}

// IsTestAcc TESTACC環境変数が指定されているかどうかを判定する
func IsTestAcc() (ok bool) {
	var acc string
	if acc, ok = os.LookupEnv("TESTACC"); !ok {
		return
	}
	acc = strings.TrimSpace(acc)
	ok, _ = strconv.ParseBool(acc)
	return
}

// PreCheckTestAcc special case TESTACC
func PreCheckTestAcc(t TestT) {
	if !IsTestAcc() {
		t.Skip("environment variable TESTACC is not truthy. skip")
	}
}

// Cleanup これはなにか
// t.Cleanup()はt.Context()がcancelledになった *後* に実行
// なのでt.Cleanup()の中でt.Context()を使っても無意味
// とはいえcontext.Background()は無限に生きるので、それはそれで困る
func Cleanup(t *testing.T, cleanupFunc func(context.Context), extra ...time.Duration) {
	const runway = 500 * time.Millisecond // test framework自身が走る余裕
	extra = append(extra, 5*time.Second)
	timeout := extra[0]

	t.Cleanup(func() {
		var deadline time.Time
		if d, ok := t.Deadline(); ok {
			deadline = d.Add(-runway)
			if deadline.Before(time.Now()) {
				// `d` is virtually expired; nothing we can do.
				deadline = d
			}
		} else {
			deadline = time.Now().Add(timeout + runway)
		}

		ctx, cancel := context.WithDeadline(context.Background(), deadline)
		defer cancel()
		cleanupFunc(ctx)
	})
}
