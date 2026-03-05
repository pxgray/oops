package shell

// Bash provides bash shell integration.
type Bash struct{}

func (b *Bash) Name() string { return "bash" }

func (b *Bash) Alias() string {
	return `oops() {
    local _cmd
    _cmd=$(HISTTIMEFORMAT='' history 1 | sed 's/^[ ]*[0-9]*[ ]*//')
    local _output
    _output=$(eval "$_cmd" 2>&1)
    local _exit=$?
    [ $_exit -eq 0 ] && { echo "Last command succeeded."; return 0; }
    local _fix
    _fix=$(OOPS_CMD="$_cmd" OOPS_OUTPUT="$_output" OOPS_EXIT="$_exit" \
        OOPS_CWD="$(pwd)" OOPS_SHELL="bash" command oops run 2>/dev/tty)
    local _ret=$?
    [ -n "$_fix" ] && eval "$_fix"
    return $_ret
}`
}
