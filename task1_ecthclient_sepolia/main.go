package main

import (
	"fmt"
	"math/big"
	"os"
	"strconv"
)

func main() {
	// ----------------------------------------------------------------
	// 通过环境变量读取配置（避免硬编码敏感信息）
	//
	// 必填：
	//   INFURA_URL      Infura Sepolia RPC 端点
	//                   例: https://sepolia.infura.io/v3/<YOUR_API_KEY>
	//
	// 查询区块（可选，默认查最新区块）：
	//   BLOCK_NUMBER    要查询的区块号，-1 或不设置表示最新区块
	//
	// 发送交易（可选，设置后才执行）：
	//   PRIVATE_KEY     发送方私钥（不含 0x 前缀）
	//   TO_ADDRESS      接收方地址（含 0x 前缀）
	//   AMOUNT_WEI      转账金额（单位: wei），默认 1000000000000000 (0.001 ETH)
	// ----------------------------------------------------------------

	rpcURL := os.Getenv("INFURA_URL")
	if rpcURL == "" {
		fmt.Println("错误: 请设置环境变量 INFURA_URL")
		fmt.Println("示例: export INFURA_URL=https://sepolia.infura.io/v3/<YOUR_API_KEY>")
		os.Exit(1)
	}

	// ---------- 任务一: 查询区块 ----------
	fmt.Println("===== 任务一: 查询区块信息 =====")
	blockNumber := int64(-1) // 默认查最新区块
	if v := os.Getenv("BLOCK_NUMBER"); v != "" {
		n, err := strconv.ParseInt(v, 10, 64)
		if err == nil {
			blockNumber = n
		}
	}
	queryBlock(rpcURL, blockNumber)

	// ---------- 任务二: 发送交易（仅当提供了私钥时执行） ----------
	privateKey := os.Getenv("PRIVATE_KEY")
	toAddress := os.Getenv("TO_ADDRESS")

	if privateKey == "" || toAddress == "" {
		fmt.Println("\n===== 任务二: 发送交易 =====")
		fmt.Println("跳过: 未设置 PRIVATE_KEY 或 TO_ADDRESS 环境变量")
		fmt.Println("设置方法:")
		fmt.Println("  export PRIVATE_KEY=<你的私钥（不含0x）>")
		fmt.Println("  export TO_ADDRESS=<接收方地址>")
		fmt.Println("  export AMOUNT_WEI=1000000000000000  # 可选，默认 0.001 ETH")
		return
	}

	amountWei := new(big.Int)
	if v := os.Getenv("AMOUNT_WEI"); v != "" {
		amountWei.SetString(v, 10)
	} else {
		amountWei.SetString("1000000000000000", 10) // 默认 0.001 ETH
	}

	fmt.Println("\n===== 任务二: 发送交易 =====")
	sendTransaction(rpcURL, privateKey, toAddress, amountWei)
}
