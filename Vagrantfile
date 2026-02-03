Vagrant.configure("2") do |config|
    # Base box
    config.vm.box = "roboxes/ubuntu2004"
    config.vm.hostname = "moodo"
    config.vm.network "private_network", type: "dhcp"
    
    # Hostmanager plugin configuration
    config.hostmanager.enabled = true
    config.hostmanager.manage_host = true
    config.hostmanager.manage_guest = true

    # Sync current project folder on host into VM at /home/vagrant/code
    # (host '.' means the folder where this Vagrantfile lives)
    config.vm.synced_folder ".", "/home/vagrant/code", type: "rsync"

    config.vm.provider :libvirt do |libvirt|
        libvirt.memory = 1024
        libvirt.cpus = 2
    end

    config.vm.network "forwarded_port", guest: 8500, host: 8500, auto_correct: true # consul
    config.vm.provision "shell", inline: <<-SHELL
        set -e
        export DEBIAN_FRONTEND=noninteractive

        apt-get update -y
        apt-get install -y apt-transport-https ca-certificates curl gnupg-agent software-properties-common

        curl -fsSL https://download.docker.com/linux/ubuntu/gpg | apt-key add -
        add-apt-repository "deb [arch=amd64] https://download.docker.com/linux/ubuntu $(lsb_release -cs) stable"

        apt-get update -y
        apt-get install -y docker-ce docker-ce-cli containerd.io

        # Add vagrant user to docker group so 'vagrant' can run docker without sudo
        usermod -aG docker vagrant

        systemctl enable docker
        systemctl restart docker
        sudo -u vagrant -H bash -c "curl -s https://raw.githubusercontent.com/canha/golang-tools-install-script/master/goinstall.sh | bash"
        sudo -u vagrant -H bash -c "curl https://raw.githubusercontent.com/jesseduffield/lazydocker/master/scripts/install_update_linux.sh | bash"
        docker compose up -d
    SHELL
end