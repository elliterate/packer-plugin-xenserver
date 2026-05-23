package common

import (
	"context"
	"fmt"

	"github.com/hashicorp/packer-plugin-sdk/multistep"
	"github.com/hashicorp/packer-plugin-sdk/net"
	"github.com/hashicorp/packer-plugin-sdk/packer"
)

type StepForwardPortOverSSH struct {
	RemotePort func(state multistep.StateBag) (int, error)
	RemoteDest func(state multistep.StateBag) (string, error)

	HostPortMin uint
	HostPortMax uint

	ResultKey string
}

func (self *StepForwardPortOverSSH) Run(ctx context.Context, state multistep.StateBag) multistep.StepAction {

	config := state.Get("commonconfig").(CommonConfig)
	ui := state.Get("ui").(packer.Ui)

	// Find a free local port:

	l, err := net.ListenRangeConfig{
		Min: int(self.HostPortMin),
		Max: int(self.HostPortMax),
	}.Listen(ctx)

	if err != nil {
		ui.Error("Error: unable to find free host port. Try providing a larger range [host_port_min, host_port_max]")
		return multistep.ActionHalt
	}

	sshHostPort := l.Port
	ui.Say(fmt.Sprintf("Creating a local port forward over SSH on local port %d", sshHostPort))

	hostAddress, _ := state.Get("ssh_address").(string)
	hostSshPort, _ := state.Get("ssh_port").(int)
	remotePort, _ := self.RemotePort(state)
	remoteDest, _ := self.RemoteDest(state)
	remoteDestFunc := RemoteDestFunc(func() (string, error) { return self.RemoteDest(state) })

	go ssh_port_forward(l, remotePort, hostAddress, hostSshPort, config.Username, config.Password, remoteDestFunc)
	ui.Say(fmt.Sprintf("Port forward setup. %d ---> %s:%d on %s", sshHostPort, remoteDest, remotePort, hostAddress))

	// Provide the local port to future steps.
	state.Put(self.ResultKey, sshHostPort)

	return multistep.ActionContinue
}

func (self *StepForwardPortOverSSH) Cleanup(state multistep.StateBag) {}
