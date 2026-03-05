package shell

// Bash provides bash shell integration.
type Bash struct{}

func (b *Bash) Name() string { return "bash" }

func (b *Bash) Alias() string {
	return `_oops_cmd=""
_oops_exit=0

_oops_record() {
    _oops_exit=$?
    _oops_cmd=$(HISTTIMEFORMAT='' history 1 | sed 's/^[[:space:]]*[0-9]*[[:space:]]*//')
}

PROMPT_COMMAND="${PROMPT_COMMAND:+$PROMPT_COMMAND; }_oops_record"

oops() {
    if [ "$_oops_exit" -eq 0 ]; then
        echo "Last command succeeded." >&2
        return 0
    fi
    local _fix
    _fix=$(OOPS_CMD="$_oops_cmd" OOPS_EXIT="$_oops_exit" \
        OOPS_CWD="$(pwd)" OOPS_SHELL="bash" command oops run 2>/dev/tty)
    local _ret=$?
    [ -n "$_fix" ] && eval "$_fix"
    return $_ret
}`
}
