package shell

// Fish provides fish shell integration.
type Fish struct{}

func (f *Fish) Name() string { return "fish" }

func (f *Fish) Alias() string {
	return `function _oops_track --on-event fish_postexec
    set -g _oops_last_cmd $argv[1]
    set -g _oops_last_exit $status
end

function oops
    if test "$_oops_last_exit" -eq 0
        echo "Last command succeeded." >&2
        return 0
    end
    set -lx OOPS_CMD $_oops_last_cmd
    set -lx OOPS_EXIT $_oops_last_exit
    set -lx OOPS_CWD (pwd)
    set -lx OOPS_SHELL fish
    set _fix (command oops run 2>/dev/tty)
    if test -n "$_fix"
        eval "$_fix"
    end
end`
}
