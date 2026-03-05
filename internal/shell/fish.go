package shell

// Fish provides fish shell integration.
type Fish struct{}

func (f *Fish) Name() string { return "fish" }

func (f *Fish) Alias() string {
	return `function oops
    set _cmd (builtin history | head -1)
    set _output (eval "$_cmd" 2>&1)
    set _exit $status
    if test $_exit -eq 0
        echo "Last command succeeded."
        return 0
    end
    set _fix (env OOPS_CMD="$_cmd" OOPS_OUTPUT="$_output" OOPS_EXIT="$_exit" \
        OOPS_CWD=(pwd) OOPS_SHELL="fish" command oops run 2>/dev/tty)
    if test -n "$_fix"
        eval "$_fix"
    end
end`
}
