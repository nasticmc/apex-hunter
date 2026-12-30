package main

import (
	"encoding/json"
	"os/exec"
	"syscall"
	"time"
)

// Fixed script. Spoken text travels as data on stdin, never as shell commands.
func nativeSpeaker() {
	const script = `$ErrorActionPreference='Stop'
 Add-Type -AssemblyName System.Speech
 $s=New-Object System.Speech.Synthesis.SpeechSynthesizer
 [Console]::InputEncoding=[System.Text.Encoding]::UTF8
 while($null -ne ($line=[Console]::ReadLine())){
 $m=ConvertFrom-Json -InputObject $line
 $s.SpeakAsyncCancelAll()
 if ($m) { $null=$s.SpeakAsync($m) }
 }`
	for {
		msg := <-speechQueue
		if msg == "" {
			continue
		}
		cmd := exec.Command("powershell.exe", "-NoLogo", "-NoProfile", "-NonInteractive", "-Command", script)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
		in, err := cmd.StdinPipe()
		if err != nil || cmd.Start() != nil {
			nativeFailed.Store(true)
			continue
		}
		nativeFailed.Store(false)
		done := make(chan struct{})
		go func() { cmd.Wait(); close(done) }()
		send := json.NewEncoder(in)
	loop:
		for {
			if send.Encode(msg) != nil {
				break
			}
			select {
			case msg = <-speechQueue:
			case <-done:
				break loop
			}
		}
		in.Close()
		nativeFailed.Store(true)
		time.Sleep(time.Second)
	}
}
