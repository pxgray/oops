package shell

// Zsh provides zsh shell integration.
type Zsh struct{}

func (z *Zsh) Name() string { return "zsh" }

func (z *Zsh) Alias() string {
	return `_oops_cmd=""
_oops_exit=0

_oops_preexec() { _oops_cmd="$1" }
_oops_precmd()  { _oops_exit=$? }

autoload -Uz add-zsh-hook
add-zsh-hook preexec _oops_preexec
add-zsh-hook precmd  _oops_precmd

oops() {
    if [ "$_oops_exit" -eq 0 ]; then
        echo "Last command succeeded." >&2
        return 0
    fi
    local _fix
    _fix=$(OOPS_CMD="$_oops_cmd" OOPS_EXIT="$_oops_exit" \
        OOPS_CWD="$(pwd)" OOPS_SHELL="zsh" command oops run 2>/dev/tty)
    local _ret=$?
    [ -n "$_fix" ] && eval "$_fix"
    return $_ret
}`
}
