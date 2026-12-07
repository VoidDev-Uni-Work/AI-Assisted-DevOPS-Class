# Verify systemd restart behavior on the target

After deploying with the Ansible playbook, verify the unit is enabled and running:

```sh
sudo systemctl is-enabled myapp.service
sudo systemctl status myapp.service --no-pager
sudo systemctl show myapp.service -p User -p Restart -p MainPID
```

The reported user should be `myapp`, and the restart policy should be `on-failure`. To simulate a process failure by killing the running process, then inspect systemd's journal:

```sh
pid=$(systemctl show --property MainPID --value myapp.service)
test "$pid" -gt 1
sudo kill -KILL "$pid"
sleep 2
sudo systemctl status myapp.service --no-pager
sudo journalctl -u myapp.service --since '2 minutes ago' --no-pager
```

The service should return to `active (running)` with a new main PID. The journal should show the process exiting due to the signal and systemd scheduling/restarting the service.
