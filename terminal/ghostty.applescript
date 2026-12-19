on run argv
    set {op, targetValue, scriptText} to argv
    tell application "Ghostty"
        if op is "list" then
            set rows to ""
            repeat with pane in terminals
                set cwd to working directory of pane
                if cwd is missing value then set cwd to ""
                if cwd contains linefeed or cwd contains return then set cwd to ""
                set rows to rows & (id of pane) & (character id 9) & cwd & linefeed
            end repeat
            return rows
        else if op is "tab" or op is "window" then
            set cfg to new surface configuration
            set initial working directory of cfg to targetValue
            if scriptText is not "" then set initial input of cfg to scriptText & return
            if op is "tab" and (count of windows) > 0 then
                new tab in front window with configuration cfg
            else
                new window with configuration cfg
            end if
            return
        end if

        if targetValue is "" then
            set pane to focused terminal of selected tab of front window
        else
            set pane to first terminal whose id is targetValue
        end if
        if op is "current" then return id of pane
        if op is "focus" then focus pane
        if scriptText is not "" then
            input text scriptText to pane
            send key "enter" to pane
        end if
    end tell
end run
