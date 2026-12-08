package main

import (
        "fmt"
	"log"
	"os"
	"os/exec"
	"strconv"
        "strings"

	//"github.com/gokrazy/gokrazy"
	"github.com/spf13/viper"
)

type Printer struct {
	Config  string `mapstructure:config`
	Printer string `mapstructure:printer`
	Webcam  string `mapstructure:webcam`
}

type Printers map[string]Printer

func config() Printers {
	viper.SetConfigFile("/etc/printers.toml")
	if err := viper.ReadInConfig(); err != nil {
		log.Fatal(fmt.Errorf("config error: %w", err))
	}

	var conf Printers
	if err := viper.Unmarshal(&conf); err != nil {
		log.Fatal(fmt.Errorf("config error: %w", err))
	}

	return conf
}

func container(args ...string) {
	cmd := exec.Command("/usr/local/bin/podman", args...)
	cmd.Env = path(os.Environ())
	cmd.Env = append(cmd.Env, "TMPDIR=/tmp")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(fmt.Errorf("container error: %w", err))
	}
}

func klipper(name string, conf Printer) {
	log.Println("goadrian: klipper: starting klipper")

	cpath := "/etc/"+conf.Config
	rpath := "/perm/"+name+"/run"
	container("run", "-td",
		"-v", "/dev:/dev",
		"-v", rpath+":/opt/printer_data/run",
		"-v", "/perm/gcode:/opt/printer_data/gcodes",
		"-v", cpath+":/opt/printer_data/config/printer.cfg",
		"--name", name+"-klipper",
		"oci-archive:/run/images/klipper")
}

func mainsail(name string, ports map[string]int) {
	log.Println("goadrian: mainsail: creating config")

	conf := `{"instancesDB":"json","instances":[`
	i := 0
	for name, port := range ports {
		if (i > 0) {
			conf += `,`
		}
		conf += `{"name":"` + name + `",`
		conf += `"hostname": "localhost",`
		conf += `"port": ` + strconv.Itoa(port) + `,`
		conf += `"path": "/"}`
	}
	conf += `]}`

	log.Println("goadrian: mainsail: starting mainsail")

	container("run", "-td",
		"-v", "/tmp/config.json:/usr/share/nginx/html/config.json",
		"-p", "8080:80",
		"--name", name+"-mainsail",
		"oci-archive:/run/images/mainsail")
}

func moonraker(name string, port int, conf Printer) {
	log.Println("goadrian: moonraker: starting moonraker")

	rpath := "/perm/"+name+"/run"
	container("run", "-td",
		"-v", "/dev:/dev",
		"-v", rpath+":/opt/printer_data/run",
		"-v", "/perm/gcode:/opt/printer_data/gcodes",
		"-v", "/etc/moonraker.conf:/opt/printer_data/config/moonraker.conf",
		"-p", strconv.Itoa(port)+":7125",
		"--name", name+"-moonraker",
		"oci-archive:/run/images/moonraker")
}

func path(env []string) []string {
    for i, entry := range env {
        envar := strings.Split(entry, "=")
        key := envar[0]

        if key == "PATH" {
            env[i] = "PATH=/user:/usr/local/bin:/usr/local/sbin:/usr/bin:/usr/sbin:/bin:/sbin"
            break
        }
    }

    return env
}

func main() {
	conf := config()

	inc := 0
	var port int
	var ports map[string]int

	//gokrazy.WaitForClock()
	
	for name, printer := range conf {
	    port = 7125 + inc
	    ports[name] = port

	    go klipper(name, printer)
	    go moonraker(name, port, printer)
	
	    inc += 1
        }

	go mainsail("adrian", ports)
}
