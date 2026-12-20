Key Sender (F13-F24) for FreeBSD (amd64)
=========================================

1. Runtime packages (if using the .tar.gz archive):
     sudo pkg install gtk3 webkit2-gtk_41

   (The .pkg archive declares these dependencies automatically.)

2. Load the uinput kernel module:
     sudo kldload uinput
     sudo sysrc kld_list+=uinput

3. Grant non-root access to /dev/uinput:
   Add the following to /etc/devfs.rules:

     [localrules=10]
     add path 'uinput' mode 0660 group operator

   Then enable the ruleset, restart devfs, and add your user to operator:
     sudo sysrc devfs_system_ruleset="localrules"
     sudo service devfs restart
     sudo pw groupmod operator -m "$USER"

   Log out and back in so the new group membership takes effect.

4. Launch the app:
     /usr/local/bin/key-sender
