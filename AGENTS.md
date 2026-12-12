# EbitenDualGridEditor — AI Agent Guide

## Required Go skill

Always invoke `golang-how-to` at the start of every Go coding, review, debugging, refactoring, documentation, or setup task. Follow its routing guidance and load the relevant secondary skills together.

## Local workspace

`go.work` uses this module and `../EbitenDualGrid`. Keep the sibling checkout available for local development. The module targets Go 1.27 (required by go-webp v2) and Ebiten v2.8.7; the toolbar uses ebitenui v0.7.3.

## Verification

Format changed Go files, then run:

```sh
go test ./...
go vet ./...
go build ./...
```

Exercise interactive editor changes with a real atlas and mask. Do not leave generated presets, screenshots, or exported textures unless they are requested deliverables.
