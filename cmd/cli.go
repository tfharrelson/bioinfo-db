package cmd

import (
	"flag"
	"log"
	"os/exec"
)

func InitializeDevDb() {
  cmd := exec.Command("docker", "run", "--restart", "always", "--publish=7687:7687", "neo4j:2025.04.0")
  err := cmd.Run()
  if err != nil {
    log.Fatalf("Initializing dev db failed: %s", err)
    panic("ahhhh")
  }
}

func main() {
  target := flag.String("target", "dev", "What environment are you trying to use?")

  flag.Parse()

  if *target != "dev" && *target != "prod" {
    panic("invalid target")
  }

  if *target == "dev" {
    InitializeDevDb()
  }
}
