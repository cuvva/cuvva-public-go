package commands

import (
	"context"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/sns"
	"github.com/cuvva/cuvva-public-go/lib/cher"
	"github.com/cuvva/cuvva-public-go/lib/config"
	"github.com/cuvva/cuvva-public-go/lib/ptr"
	"github.com/cuvva/cuvva-public-go/tools/cdep"
	"github.com/cuvva/cuvva-public-go/tools/cdep/app"
	"github.com/cuvva/cuvva-public-go/tools/cdep/parsers"
	"github.com/pkg/errors"
	"github.com/spf13/cobra"
)

func init() {
	UpdateDefaultCmd.Flags().BoolP("prod", "", false, "Work on prod")
	UpdateDefaultCmd.Flags().BoolP("dry-run", "", false, "Dry run only?")
	UpdateDefaultCmd.Flags().StringSliceP("overrule-checks", "", []string{}, "Overrule checks the tool does")
	UpdateDefaultCmd.Flags().StringP("message", "m", "", "More details about the deployment")
	UpdateDefaultCmd.Flags().StringP("commit", "c", "", "Commit hash to use")

	UpdateDefaultCmd.Flags().StringSlice("image", nil, "Only update services running this docker image, e.g. go-services (repeat for more than one)")
	UpdateDefaultCmd.Flags().Bool("force", false, "Deploy services even if their image hasn't been built for the commit yet, or ECR can't be checked")

	UpdateDefaultCmd.Flags().MarkHidden("overrule-checks")

	var envs string
	types := strings.Join(cdep.ListTypes(), ", ")

	for _, env := range cdep.ListEnvironments("*") {
		envs = fmt.Sprintf("%s - %s\n", envs, env)
	}
	UpdateDefaultCmd.SetHelpTemplate(fmt.Sprintf(helpTemplateUpdateDefault, types, envs))
}

// UpdateDefaultCmd is the update-default command
var UpdateDefaultCmd = &cobra.Command{
	Use:   "update-default [type] [env]",
	Short: "Update the default commit for all services or lambdas",
	Long:  "Please read the README.md file",
	Example: strings.Join([]string{
		"update-default services avocado",
		"update-default services avocado -c f1ec178befe6ed26ce9cec0aa419c763c203bc92",
		"update-default services nonprod --image go-services",
		"update-default services avocado --image js-services --image js-quote",
		"update-default services nonprod --force",
		"update-default lambda nonprod",
	}, "\n"),
	Args: updateDefaultArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx := context.Background()

		useProd, err := cmd.Flags().GetBool("prod")
		if err != nil {
			return err
		}

		dryRun, err := cmd.Flags().GetBool("dry-run")
		if err != nil {
			return nil
		}

		message, err := cmd.Flags().GetString("message")
		if err != nil {
			return err
		}

		commit, err := cmd.Flags().GetString("commit")
		if err != nil {
			return err
		}

		force, err := cmd.Flags().GetBool("force")
		if err != nil {
			return err
		}

		images, err := cmd.Flags().GetStringSlice("image")
		if err != nil {
			return err
		}

		params, err := parsers.Parse(args, useProd)
		if err != nil {
			return err
		}

		params.Force = force
		params.Images = images

		params.Branch = cdep.DefaultBranch
		params.Message = message
		params.Commit = commit

		awsSession, err := session.NewSessionWithOptions(session.Options{
			Profile: "root",
			Config: aws.Config{
				Region:      ptr.String("eu-west-1"),
				Credentials: config.AWS{}.Credentials(),
			},
		})
		if err != nil {
			return errors.Wrap(err, "aws:")
		}

		sns := sns.New(awsSession)

		a := &app.App{
			DryRun: dryRun,
			SNS:    sns,
		}

		overruleChecks, err := cmd.Flags().GetStringSlice("overrule-checks")
		if err != nil {
			return err
		}

		err = a.UpdateDefault(ctx, params, overruleChecks)
		warnDeprecatedEnvironment(params)

		return err
	},
}

func updateDefaultArgs(cmd *cobra.Command, args []string) error {
	system := "nonprod"
	if useProd, err := cmd.Flags().GetBool("prod"); err == nil && useProd {
		system = "prod"
	}

	switch len(args) {
	case 1:
		if _, err := cdep.ParseTypeArg(args[0]); err != nil {
			return err
		}
	case 2:
		if err := cdep.ValidateSystemEnvironment(system, args[1]); err != nil {
			return err
		}
	}

	switch true {
	case len(args) == 0:
		return cher.New("missing_type", cher.M{"allowed": cdep.ListTypes()})
	case len(args) == 1:
		return cher.New("missing_environment", cher.M{"allowed": cdep.ListEnvironments(system)})
	case len(args) == 2:
		return nil
	default:
		return cher.New("unknown_arguments", nil)
	}
}

const helpTemplateUpdateDefault = `{{with (or .Long .Short)}}{{. | trimTrailingWhitespaces}}

{{end}}{{if or .Runnable .HasSubCommands}}{{.UsageString}}{{end}}
Allowed types: %s

Allowed environments:
%s`
