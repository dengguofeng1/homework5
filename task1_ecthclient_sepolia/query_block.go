package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum/ethclient"
)

// queryBlock 连接 Sepolia 测试网并查询指定区块信息
func queryBlock(rpcURL string, blockNumber int64) {
	// 1. 连接到 Sepolia 节点
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("连接节点失败: %v", err)
	}
	defer client.Close()
	fmt.Println("已连接到 Sepolia 测试网络")

	ctx := context.Background()

	// 2. 查询链 ID（确认网络）
	chainID, err := client.ChainID(ctx)
	if err != nil {
		log.Fatalf("获取 ChainID 失败: %v", err)
	}
	fmt.Printf("Chain ID: %s (Sepolia = 11155111)\n\n", chainID)

	// 3. 查询指定区块
	var blockNum *big.Int
	if blockNumber < 0 {
		blockNum = nil // nil 表示最新区块
		fmt.Println("查询: 最新区块")
	} else {
		blockNum = big.NewInt(blockNumber)
		fmt.Printf("查询: 区块 #%d\n", blockNumber)
	}

	block, err := client.BlockByNumber(ctx, blockNum)
	if err != nil {
		log.Fatalf("查询区块失败: %v", err)
	}

	// 4. 输出区块信息
	fmt.Println("========== 区块信息 ==========")
	fmt.Printf("区块号:       %s\n", block.Number())
	fmt.Printf("区块哈希:     %s\n", block.Hash().Hex())
	fmt.Printf("父区块哈希:   %s\n", block.ParentHash().Hex())
	fmt.Printf("时间戳:       %s\n", time.Unix(int64(block.Time()), 0).UTC().Format("2006-01-02 15:04:05 UTC"))
	fmt.Printf("矿工/验证者:  %s\n", block.Coinbase().Hex())
	fmt.Printf("Gas 限制:     %d\n", block.GasLimit())
	fmt.Printf("Gas 使用量:   %d\n", block.GasUsed())
	fmt.Printf("交易数量:     %d\n", len(block.Transactions()))
	fmt.Printf("Nonce:        %d\n", block.Nonce())
	if block.BaseFee() != nil {
		fmt.Printf("基础费用:     %s wei\n", block.BaseFee())
	}
	fmt.Println("==============================")

	// 5. 列出前 5 笔交易哈希（如果有）
	txs := block.Transactions()
	if len(txs) > 0 {
		limit := 5
		if len(txs) < limit {
			limit = len(txs)
		}
		fmt.Printf("\n前 %d 笔交易:\n", limit)
		for i := 0; i < limit; i++ {
			fmt.Printf("  [%d] %s\n", i+1, txs[i].Hash().Hex())
		}
	}
}
