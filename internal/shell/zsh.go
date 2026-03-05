package shell

// Zsh provides zsh shell integration.
type Zsh struct{}

func (z *Zsh) Name() string { return "zsh" }

func (z *Zsh) Alias() string {
	return `oops() {
    local _cmd
    _cmd=$(fc -ln -1)
    _cmd="${_cmd#"${_cmd%%[![:space:]]*}"}"
    local _output
    _output=$(eval "$_cmd" 2>&1)
    local _exit=$?
    [ $_exit -eq 0 ] && { echo "Last command succeeded."; return 0; }
    local _fix
    _fix=$(OOPS_CMD="$_cmd" OOPS_OUTPUT="$_output" OOPS_EXIT="$_exit" \
        OOPS_CWD="$(pwd)" OOPS_SHELL="zsh" command oops run 2>/dev/tty)
    local _ret=$?
    [ -n "$_fix" ] && eval "$_fix"
    return $_ret
}`
}
