#!/usr/bin/env bats

bats_require_minimum_version 1.5.0

export SYSTEM_NAME="$(uname -s | tr '[:upper:]' '[:lower:]')"
export LAMBDA_BUILDER_BIN="build/$SYSTEM_NAME/lambda-builder-amd64"

setup_file() {
  make prebuild "$LAMBDA_BUILDER_BIN"
}

teardown_file() {
  make clean
}

@test "[cli] version" {
  run $LAMBDA_BUILDER_BIN version
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ -n "$output" ]]
}

@test "[cli] --version" {
  run $LAMBDA_BUILDER_BIN --version
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ -n "$output" ]]
}

@test "[cli] build --help" {
  run $LAMBDA_BUILDER_BIN build --help
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  for flag in --build-env --build-image --builder --generate-image --handler --image-env --label --port --quiet --run-image --tag --working-directory --write-procfile --no-color; do
    [[ "$output" == *"$flag "* ]]
  done
  [[ "$output" == *"-t, --tag"* ]]
}

@test "[cli] build accepts existing flags" {
  run $LAMBDA_BUILDER_BIN build --quiet --builder go --port 5000 -t foo:bar --label a=b --build-env A=B --image-env A=B --handler h --build-image x --run-image y --generate-image --write-procfile --no-color --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"does not exist"* ]]
}

@test "[cli] FORCE_COLOR colors output" {
  FORCE_COLOR=1 run $LAMBDA_BUILDER_BIN build --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *$'\e['* ]]
}

@test "[cli] --no-color disables colors" {
  FORCE_COLOR=1 run $LAMBDA_BUILDER_BIN build --no-color --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]

  FORCE_COLOR=1 run $LAMBDA_BUILDER_BIN --no-color build --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]

  FORCE_COLOR=1 NO_COLOR=1 run $LAMBDA_BUILDER_BIN build --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]

  FORCE_COLOR=1 LAMBDA_BUILDER_NO_COLOR=1 run $LAMBDA_BUILDER_BIN build --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *$'\e['* ]]
}

@test "[cli] help build" {
  run $LAMBDA_BUILDER_BIN help build
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ "$output" == *"--working-directory"* ]]
}

@test "[cli] no arguments" {
  run $LAMBDA_BUILDER_BIN
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 2 ]]
  [[ "$output" == *"USAGE"* ]]
}

@test "[cli] unknown command" {
  run -127 $LAMBDA_BUILDER_BIN nonexistent-command
  echo "output: $output"
  echo "status: $status"
  [[ "$output" == *"Unknown command"* ]]
}

@test "[cli] build accepts flag=value forms" {
  run $LAMBDA_BUILDER_BIN build --builder=go --port=5000 --tag=foo:bar --label=a=b --build-env=A=B --image-env=A=B --handler=h --build-image=x --run-image=y --working-directory=tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"does not exist"* ]]
}

@test "[cli] build rejects positional arguments" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/nonexistent stray-arg
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 2 ]]
}

@test "[cli] --quiet hides headers" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/not-detected
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" == *"Detecting builder"* ]]

  run $LAMBDA_BUILDER_BIN build --quiet --working-directory tests/not-detected
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
  [[ "$output" != *"Detecting builder"* ]]
  [[ "$output" == *"no builder detected"* ]]
}

@test "[cli] build rejects unknown flags" {
  run $LAMBDA_BUILDER_BIN build --nonexistent-flag
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 2 ]]
  [[ "$output" == *"unknown flag"* ]]
}

@test "[build] write procfile" {
  skip "This test does not run correctly in Github Actions due to use of embedded docker"
  run $LAMBDA_BUILDER_BIN build --working-directory tests/go --write-procfile
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ -f tests/go/Procfile ]]
}

@test "[build] dotnet6" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/dotnet6
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] go" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/go
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] go quiet" {
  run $LAMBDA_BUILDER_BIN build --quiet --working-directory tests/go
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
  [[ -f tests/go/lambda.zip ]]
  [[ "$output" != *"Detecting builder"* ]]
  [[ "$output" != *"Generating temporary"* ]]
  [[ "$output" != *"Current zip file size"* ]]
}

@test "[build] go without go modules" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/go-nomod
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] hooks" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/hooks
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] lambda.yml" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/lambda.yml
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] lambda.yml-invalid-image" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/lambda.yml-invalid-image
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
}

@test "[build] lambda.yml-nonexistent-builder" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/lambda.yml-nonexistent-builder
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
}

@test "[build] npm" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/npm
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] nonexistent" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/nonexistent
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
}

@test "[build] non-detected" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/non-detected
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 1 ]]
}

@test "[build] pip" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/pip
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] pip-runtime" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/pip-runtime
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] pipenv" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/pipenv
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] poetry" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/poetry
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}

@test "[build] ruby" {
  run $LAMBDA_BUILDER_BIN build --working-directory tests/ruby
  echo "output: $output"
  echo "status: $status"
  [[ "$status" -eq 0 ]]
}
