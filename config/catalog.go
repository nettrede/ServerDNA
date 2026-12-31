package config

// Catalog is compiled into the binary. No local configuration is executed.
type Service struct {
	Label, Units, Process string
	Security              bool
}

var Catalog = []Service{
	{"Docker", "docker", "dockerd", false}, {"Nginx", "nginx", "nginx", false}, {"Apache", "apache2 httpd", "apache2 httpd", false},
	{"OpenSSH", "ssh sshd", "sshd", true}, {"Fail2ban", "fail2ban", "fail2ban-server", true},
	{"MariaDB", "mariadb", "mariadbd", false}, {"MySQL", "mysql mysqld", "mysqld", false}, {"PostgreSQL", "postgresql", "postgres", false},
	{"Redis", "redis redis-server", "redis-server", false}, {"Caddy", "caddy", "caddy", false},
	{"UFW", "ufw", "", true}, {"Firewalld", "firewalld", "firewalld", true}, {"Auto updates", "unattended-upgrades", "", true},
}
