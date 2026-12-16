# bash completion for gik and giki: flags, client names after -c, and the
# known repos (from gik -l) matched on their last path component.
# Written for bash 3.2 too (no mapfile, no ${x,,}).

_gik() {
    local cur prev p base line
    cur=${COMP_WORDS[COMP_CWORD]}
    prev=${COMP_WORDS[COMP_CWORD-1]}
    COMPREPLY=()

    case $prev in
        -c | --client)
            while IFS= read -r line; do COMPREPLY+=("$line"); done < <(compgen -W 'gitkraken sourcegit lazygit' -- "$cur")
            return
            ;;
    esac

    case $cur in
        -*)
            while IFS= read -r line; do COMPREPLY+=("$line"); done < <(compgen -W '-n -i -c -l -v -j -C -h --dry-run --interactive --client --list --verbose --json --check --help --version' -- "$cur")
            return
            ;;
        /* | ./* | ../* | '~'* | . | ..)
            while IFS= read -r line; do COMPREPLY+=("$line"); done < <(compgen -d -- "$cur")
            return
            ;;
    esac

    local restore
    restore=$(shopt -p nocasematch)
    shopt -s nocasematch
    while IFS= read -r p; do
        base=${p##*/}
        if [[ $base == *"$cur"* ]]; then
            COMPREPLY+=("$p")
        fi
    done < <(gik -l 2>/dev/null)
    eval "$restore"

    if ((${#COMPREPLY[@]} == 0)); then
        while IFS= read -r line; do COMPREPLY+=("$line"); done < <(compgen -d -- "$cur")
    fi
}

complete -o filenames -F _gik gik giki
