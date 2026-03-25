# Copyright 2025 The qbecc Authors. All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

.PHONY:	all asm bench build_all_targets clean edit editor work test todo \
	review shorttest csmith bgsmith rsync shortertest

GOOS := $(shell go env GOOS)
GOARCH := $(shell go env GOARCH)

all: editor
	golint
	staticcheck

asm:
	echo "//go:build ignore" > atomic_${GOOS}_${GOARCH}.s
	cc -S atomic.c -o - | sed 's/\.L/.L_/g' > atomic.s
	cat atomic.s >> atomic_${GOOS}_${GOARCH}.s
	rm atomic.s

bench:
	go test -timeout 24h -run @ -bench . -benchtime 5s 2>&1 | go run benchreport.go

build_all_targets:
	GOOS=freebsd GOARCH=amd64 go test -c -o /dev/null
	GOOS=linux GOARCH=amd64 go test -c -o /dev/null
	GOOS=linux GOARCH=arm64 go test -c -o /dev/null
	GOOS=netbsd GOARCH=amd64 go test -c -o /dev/null
	GOOS=openbsd GOARCH=amd64 go test -c -o /dev/null
	GOOS=openbsd GOARCH=arm64 go test -c -o /dev/null

clean:
	rm -f log-* cpu.test mem.test *.out go.work*
	go clean

csmith:
	go test -v -timeout 24h -run TestCSmith -trc

edit:
	@touch log
	@if [ -f "Session.vim" ]; then gvim -S & else gvim -p Makefile ../go.mod builder.json *.h *.go & fi

editor: asm parser.go
	stringer -type=fileType,symbolType,mode,refType
	gofmt -l -s -w .
	go test -c -o /dev/null
	go build -o /dev/null benchreport.go
	go build -o /dev/null logextractor.go
	go install -v  ..
	staticcheck 2>&1

parser.go: qbe.ebnf
	# egg qbe.ebnf -dbg -o parser.go -package qbecc -type QBEParser -constprefix QBE -typeprefix QBE -varprefix QBE
	egg qbe.ebnf -o parser.go -package qbecc -type QBEParser -constprefix QBE -typeprefix QBE -varprefix QBE
	sed -i 's/\<QBETOK_/QBE_/g' parser.go

work:
	rm -f go.work*
	go work init
	go work use .

test:
	go test -v -timeout 24h

todo:
	go test -short -v -timeout 24h -run TestExec 2>&1 | tee log || true
	grep -a \
		' FAIL: ~' log | \
		sed 's/.* FAIL: \(.*\)/\1/p' | \
		sed 's/\.c signal.*/.c/' | \
		sed 's/\.c exit status.*/.c/' | \
		LC_ALL=C sort -u 2>&1 > \
		log-todo
	grep -a -o 'instruction.*' log | sort -u 2>&1 >> log-todo
	grep -a -o 'PANIC:.*\.go:[0-9]\+:' log | sort -u 2>&1 >> log-todo
	grep -a 'VET' log | tee -a log-todo
	grep -a 'EXEC' log | tee -a log-todo
	grep -a 'EQUA' log | tee -a log-todo
	grep -a -o 'passed=.*' log | tee -a log-todo

review:
	echo -n > log-review
	for f in $(shell ls *.h *.go | sort) ; \
		do echo "File:" $$f >> log-review ; \
		echo >> log-review; \
		echo '```' >> log-review; \
		cat $$f >> log-review; \
		echo '```' >> log-review; \
		echo >> log-review; \
		done
	ls -l log-review

shorttest:
	go test -v -timeout 24h -short -failfast -no-valgrind

shortertest:
	go test -v -timeout 24h -short -failfast -no-valgrind -skipgoabi0

bgsmith:
	GOMAXPROCS=1 go test -v -timeout 2400h -run TestCSmith -trc -csmithn 1000000 -csmith 2399h

rsync:
	rsync -avz --delete ../../qbecc/ rpi5:src/modernc.org/qbecc/
