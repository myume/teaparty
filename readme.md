# teaparty

Mass github to forgejo migration tool.

## Usage

Build the binary and run it or just `go run .` in the root folder.

The script pulls credentials from GITHUB_TOKEN, FORGEJO_TOKEN, and FORGEJO_URL
env variables, if they are missing you will be prompted to provide them. There
is a example envrc file for anyone using direnv.

*In classic programmar fashion, it took me longer to code this than just manually porting each repo.*
