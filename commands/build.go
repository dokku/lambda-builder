package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"lambda-builder/builders"
	"lambda-builder/io"
	"lambda-builder/ui"

	"github.com/google/uuid"
	"github.com/josegonzalez/cli-skeleton/command"
	"github.com/mitchellh/cli"
	"github.com/posener/complete"
	flag "github.com/spf13/pflag"
)

type BuildCommand struct {
	command.Meta

	buildEnv         []string
	builder          string
	buildImage       string
	generateRunImage bool
	handler          string
	imageEnv         []string
	imageTag         string
	labels           []string
	port             int
	runImage         string
	workingDirectory string
	writeProcfile    bool
}

func (c *BuildCommand) Name() string {
	return "build"
}

func (c *BuildCommand) Synopsis() string {
	return "Builds a lambda function"
}

func (c *BuildCommand) Help() string {
	return command.CommandHelp(c)
}

func (c *BuildCommand) Examples() []command.Example {
	return []command.Example{
		{
			Description: "Builds a lambda.zip for the current directory",
			Command:     fmt.Sprintf("%s %s", c.AppName(), c.Name()),
		},
	}
}

func (c *BuildCommand) Arguments() []command.Argument {
	args := []command.Argument{}
	return args
}

func (c *BuildCommand) AutocompleteArgs() complete.Predictor {
	return complete.PredictNothing
}

func (c *BuildCommand) FlagSet() *flag.FlagSet {
	workingDirectory, err := os.Getwd()
	if err != nil {
		panic(err)
	}

	f := c.Meta.FlagSet(c.Name(), command.FlagSetClient)
	f.BoolVar(&c.generateRunImage, "generate-image", false, "build a docker image")
	f.BoolVar(&c.writeProcfile, "write-procfile", false, "writes a Procfile if a handler is specified or detected")
	f.IntVar(&c.port, "port", -1, "set the default port for the lambda to listen on")
	f.StringVar(&c.builder, "builder", "", "set the builder to use")
	f.StringVar(&c.buildImage, "build-image", "", "set the build-image to use")
	f.StringVar(&c.handler, "handler", "", "handler override to specify as the default command to run in a built image")
	f.StringVar(&c.runImage, "run-image", "", "set the run-image to use")
	f.StringVar(&c.workingDirectory, "working-directory", workingDirectory, "working directory")
	f.StringVarP(&c.imageTag, "tag", "t", "", "name and optionally a tag in the 'name:tag' format")
	f.StringArrayVar(&c.buildEnv, "build-env", []string{}, "environment variables to be set for the build context")
	f.StringArrayVar(&c.imageEnv, "image-env", []string{}, "environment variables to be committed to a built image")
	f.StringArrayVar(&c.labels, "label", []string{}, "set metadata for an image")
	return f
}

func (c *BuildCommand) AutocompleteFlags() complete.Flags {
	return command.MergeAutocompleteFlags(
		c.Meta.AutocompleteFlags(command.FlagSetClient),
		complete.Flags{
			"--build-env":         complete.PredictAnything,
			"--build-image":       complete.PredictAnything,
			"--builder":           complete.PredictSet("dotnet", "go", "nodejs", "python", "ruby"),
			"--generate-image":    complete.PredictNothing,
			"--handler":           complete.PredictAnything,
			"--image-env":         complete.PredictAnything,
			"--label":             complete.PredictAnything,
			"--port":              complete.PredictAnything,
			"--run-image":         complete.PredictAnything,
			"-t":                  complete.PredictAnything,
			"--tag":               complete.PredictAnything,
			"--working-directory": complete.PredictAnything,
			"--write-procfile":    complete.PredictNothing,
		},
	)
}

func (c *BuildCommand) Run(args []string) int {
	return command.Execute(c, args, func(arguments map[string]command.Argument) error {
		return c.run()
	})
}

func (c *BuildCommand) run() error {
	var err error
	c.workingDirectory, err = filepath.Abs(c.workingDirectory)
	if err != nil {
		return err
	}

	logger, ok := zerologUi(c.Ui)
	if !ok {
		return errors.New("Unable to fetch logger from cli")
	}

	if !io.FolderExists(c.workingDirectory) {
		return fmt.Errorf("Working directory '%s' does not exist", c.workingDirectory)
	}

	if io.FileExistsInDirectory(c.workingDirectory, "lambda.zip") {
		c.Ui.Warn("Removing existing lambda.zip from working directory")
		os.Remove(filepath.Join(c.workingDirectory, "lambda.zip"))
	}

	identifier := uuid.New().String()
	config := builders.Config{
		BuildEnv:          c.buildEnv,
		Builder:           c.builder,
		BuilderBuildImage: c.buildImage,
		BuilderRunImage:   c.runImage,
		GenerateRunImage:  c.generateRunImage,
		Identifier:        identifier,
		ImageEnv:          c.imageEnv,
		ImageLabels:       c.labels,
		ImageTag:          c.imageTag,
		Port:              c.port,
		RunQuiet:          c.IsQuiet(),
		WorkingDirectory:  c.workingDirectory,
		WriteProcfile:     c.writeProcfile,
	}

	c.header(logger, "Detecting builder")
	builder, err := detectBuilder(config)
	if err != nil {
		return err
	}

	c.Ui.Info(fmt.Sprintf("Detected %s builder", builder.Name()))

	c.header(logger, fmt.Sprintf("Building app with image %s", builder.GetBuildImage()))
	if err := builder.Execute(); err != nil {
		return err
	}

	zipPath := filepath.Join(c.workingDirectory, "lambda.zip")
	c.header(logger, fmt.Sprintf("Wrote %s", zipPath))
	sizeInBytes, err := io.FileSize(zipPath)
	if err != nil {
		return fmt.Errorf("Error getting filesize for %s: %s", zipPath, err.Error())
	}

	sizeInKB := io.BytesToKilobytes(sizeInBytes)
	sizeInMB := io.BytesToMegabytes(sizeInBytes)
	if sizeInMB >= 50 {
		c.Ui.Warn(fmt.Sprintf("Surpassed AWS Lambda 50MB zip file limit: %dMB (%dKB)", sizeInMB, sizeInKB))
		c.Ui.Warn("Consider using Docker Images for lambda function distribution")
	} else {
		c.Ui.Info(fmt.Sprintf("Current zip file size: %dMB (%dKB)", sizeInMB, sizeInKB))
	}

	return nil
}

// header logs a progress header, unless --quiet was passed
func (c *BuildCommand) header(logger *ui.ZerologUi, message string) {
	if c.IsQuiet() {
		return
	}
	logger.LogHeader1(message)
}

// zerologUi returns the lambda-builder logger, unwrapping any ui wrappers
// added by the cli framework
func zerologUi(u cli.Ui) (*ui.ZerologUi, bool) {
	for u != nil {
		if z, ok := u.(*ui.ZerologUi); ok {
			return z, true
		}

		w, ok := u.(interface{ Unwrap() cli.Ui })
		if !ok {
			return nil, false
		}
		u = w.Unwrap()
	}

	return nil, false
}

func detectBuilder(config builders.Config) (builders.Builder, error) {
	var builder builders.Builder
	var err error
	bs := []builders.Builder{}

	lambdaYML, err := builders.ParseLambdaYML(config)
	if err != nil {
		return nil, err
	}

	builder, err = builders.NewDotnetBuilder(config)
	if err != nil {
		return nil, err
	}
	bs = append(bs, builder)

	builder, err = builders.NewGoBuilder(config)
	if err != nil {
		return nil, err
	}
	bs = append(bs, builder)

	builder, err = builders.NewNodejsBuilder(config)
	if err != nil {
		return nil, err
	}
	bs = append(bs, builder)

	builder, err = builders.NewPythonBuilder(config)
	if err != nil {
		return nil, err
	}
	bs = append(bs, builder)

	builder, err = builders.NewRubyBuilder(config)
	if err != nil {
		return nil, err
	}
	bs = append(bs, builder)

	selectedImage := lambdaYML.Builder
	if config.Builder != "" {
		selectedImage = config.Builder
	}
	for _, builder := range bs {
		if selectedImage != "" && selectedImage != builder.Name() {
			continue
		}

		if builder.Detect() {
			return builder, nil
		}
	}

	return nil, errors.New("no builder detected")
}
