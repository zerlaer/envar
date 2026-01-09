package main

import (
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/spf13/viper"
)

type Config struct {
	Go struct {
		GoPath      string `mapstructure:"gopath"`
		GoProxy     string `mapstructure:"goproxy"`
		Go111Module string `mapstructure:"go111module"`
	} `mapstructure:"go"`
	Python struct {
		PipMirror string `mapstructure:"pip_mirror"`
	} `mapstructure:"python"`
	Node struct {
		NpmMirror string `mapstructure:"npm_mirror"`
	} `mapstructure:"node"`
}

func main() {
	// 加载配置文件
	config, err := loadConfig()
	if err != nil {
		fmt.Printf("加载配置文件失败: %v\n", err)
		os.Exit(1)
	}
	// 配置Go环境变量
	if err := configureGo(config); err != nil {
		fmt.Printf("配置Go环境失败: %v\n", err)
	}

	// 配置Python pip镜像
	if err := configurePython(config); err != nil {
		fmt.Printf("配置Python环境失败: %v\n", err)
	}

	// 配置Node.js镜像
	if err := configureNode(config); err != nil {
		fmt.Printf("配置Node.js环境失败: %v\n", err)
	}

	fmt.Println("配置完成！")

	// 保持控制台窗口不消失
	fmt.Println("按任意键退出...")
	fmt.Scanln()
}

func loadConfig() (*Config, error) {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("读取配置文件错误: %w", err)
	}

	var config Config
	if err := viper.Unmarshal(&config); err != nil {
		return nil, fmt.Errorf("无法将配置解码为结构体: %w", err)
	}

	return &config, nil
}

func configureGo(config *Config) error {
	fmt.Println("正在配置Go环境变量...")
	// 设置环境变量
	envVars := map[string]string{
		"GO111MODULE": config.Go.Go111Module,
		"GOPATH":      config.Go.GoPath,
		"GOPROXY":     config.Go.GoProxy,
	}
	for key, value := range envVars {
		if value != "" {
			if err := setEnvVar(key, value); err != nil {
				return err
			}
			fmt.Printf("  %s: %s\n", key, value)
		}
	}
	return nil
}

func configurePython(config *Config) error {
	fmt.Println("正在配置Python pip镜像...")
	if config.Python.PipMirror == "" {
		return nil
	}
	cmd := exec.Command("pip", "config", "set", "global.index-url", config.Python.PipMirror)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("pip配置失败: %v, 输出: %s", err, output)
	}
	fmt.Printf("  pip镜像已设置为: %s\n", config.Python.PipMirror)
	fmt.Printf("  Output: %s\n", strings.TrimSpace(string(output)))
	return nil
}

func configureNode(config *Config) error {
	fmt.Println("正在配置Node.js镜像...")
	// 设置npm镜像
	if config.Node.NpmMirror != "" {
		cmd := exec.Command("npm", "config", "set", "registry", config.Node.NpmMirror)
		output, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("npm配置失败: %v, 输出: %s", err, output)
		}
		fmt.Printf("  npm镜像已设置为: %s\n", config.Node.NpmMirror)
	}
	return nil
}

func setEnvVar(key, value string) error {
	switch runtime.GOOS {
	case "windows":
		// 在Windows上设置系统级环境变量（需要管理员权限）
		cmd := exec.Command("setx", "/m", key, value)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("设置 %s 失败 (需要管理员权限): %w", key, err)
		}
	case "linux":
		// 提示用户添加到/etc/profile
		envFile := "/etc/profile"
		fmt.Printf("  注意: %s=%s 已临时设置。要永久生效，请将以下行添加到 %s:\n", key, value, envFile)
		fmt.Printf("  export %s=%s\n", key, value)
		os.Setenv(key, value)
	case "darwin":
		// 提示用户添加到~/.zshrc
		envFile := "~/.zshrc"
		fmt.Printf("  注意: %s=%s 已临时设置。要永久生效，请将以下行添加到 %s:\n", key, value, envFile)
		fmt.Printf("  export %s=%s\n", key, value)
		os.Setenv(key, value)
	default:
		return fmt.Errorf("不支持的操作系统: %s", runtime.GOOS)
	}
	return nil
}
