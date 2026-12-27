function wts -w 'wt switch --create' --description 'Create a worktree and open it in a new Rex session'
    wt switch --no-cd --create $argv -x rex -- session new --cwd '{{ worktree_path }}' '{{ worktree_name }}' -- fish
end
