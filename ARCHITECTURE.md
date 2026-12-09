# Architecture

## Finding a command's fields

Help, completion, man pages and flag parsing all ask go-config's `Config.Find` what a command's config holds, with the same sources `Execute` assigns from. `Find` reports the fields of the injector's registered modules alongside the command's own, so every one of them covers the modules without the command tree pointing at them.

`Build` finds every command's fields once the options have run, because the `Injector` option is what brings the modules. That is when it lays out each command's positional arguments, modules' included, and it is what makes `Build` panic on fields that disagree, such as two fields giving one argument index different names, rather than the first `Execute` that reaches the command.

A command without a config is assigned an empty struct, so its modules are populated and its fields found like any other command's. That keeps modules applying to the whole program: a module's flags are accepted on every command because they reach the module on every command, and its arguments are part of every command's layout, so they have to fit each one.

Which arguments are left over is go-config's `args.Source.Validate`, given the command's layout. It reads the words and the layout rather than anything an `Assign` did, so a command gets the same answer however its config was assigned.
