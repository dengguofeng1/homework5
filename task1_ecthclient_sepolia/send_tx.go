package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// sendTransaction 构造、签名并发送一笔 ETH 转账交易
func sendTransaction(rpcURL, privateKeyHex, toAddress string, amountWei *big.Int) {
	// 1. 连接节点
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		log.Fatalf("连接节点失败: %v", err)
	}
	defer client.Close()
	fmt.Println("已连接到 Sepolia 测试网络")

	ctx := context.Background()

	// 2. 加载私钥
	privateKey, err := crypto.HexToECDSA(privateKeyHex)
	if err != nil {
		log.Fatalf("解析私钥失败: %v", err)
	}

	// 3. 获取发送方地址
	publicKey := privateKey.Public().(*ecdsa.PublicKey)
	fromAddress := crypto.PubkeyToAddress(*publicKey)
	fmt.Printf("发送方地址: %s\n", fromAddress.Hex())

	// 4. 查询发送方余额
	balance, err := client.BalanceAt(ctx, fromAddress, nil)
	if err != nil {
		log.Fatalf("查询余额失败: %v", err)
	}
	fmt.Printf("发送方余额: %s wei\n", balance)

	// 5. 获取 Nonce
	nonce, err := client.PendingNonceAt(ctx, fromAddress)
	if err != nil {
		log.Fatalf("获取 Nonce 失败: %v", err)
	}
	fmt.Printf("Nonce: %d\n", nonce)

	// 6. 获取 Gas Price（基于 EIP-1559）
	// 建议使用 SuggestGasTipCap + BaseFee 构造 EIP-1559 交易
	gasTipCap, err := client.SuggestGasTipCap(ctx) // 矿工小费
	if err != nil {
		log.Fatalf("获取 GasTipCap 失败: %v", err)
	}

	// 获取最新区块的 BaseFee
	latestHeader, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		log.Fatalf("获取最新区块头失败: %v", err)
	}
	baseFee := latestHeader.BaseFee

	// maxFeePerGas = 2 * baseFee + gasTipCap（常见策略，保证被打包）
	gasFeeCap := new(big.Int).Add(
		new(big.Int).Mul(baseFee, big.NewInt(2)),
		gasTipCap,
	)

	// 7. 获取链 ID
	chainID, err := client.ChainID(ctx)
	if err != nil {
		log.Fatalf("获取 ChainID 失败: %v", err)
	}

	// 8. 构造 EIP-1559 动态费用交易
	to := common.HexToAddress(toAddress)
	gasLimit := uint64(21000) // 标准 ETH 转账固定 Gas

	txData := &types.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     nonce,
		GasTipCap: gasTipCap,
		GasFeeCap: gasFeeCap,
		Gas:       gasLimit,
		To:        &to,
		Value:     amountWei,
		Data:      nil, // 简单转账，无附加数据
	}
	tx := types.NewTx(txData)

	// 9. 使用私钥签名交易
	signer := types.LatestSignerForChainID(chainID)
	signedTx, err := types.SignTx(tx, signer, privateKey)
	if err != nil {
		log.Fatalf("签名交易失败: %v", err)
	}

	// 10. 发送交易
	err = client.SendTransaction(ctx, signedTx)
	if err != nil {
		log.Fatalf("发送交易失败: %v", err)
	}

	fmt.Println("\n========== 交易已提交 ==========")
	fmt.Printf("交易哈希:   %s\n", signedTx.Hash().Hex())
	fmt.Printf("发送方:     %s\n", fromAddress.Hex())
	fmt.Printf("接收方:     %s\n", toAddress)
	fmt.Printf("金额:       %s wei\n", amountWei)
	fmt.Printf("Gas 限制:   %d\n", gasLimit)
	fmt.Printf("GasTipCap:  %s wei\n", gasTipCap)
	fmt.Printf("GasFeeCap:  %s wei\n", gasFeeCap)
	fmt.Printf("Nonce:      %d\n", nonce)
	fmt.Println("================================")
	fmt.Printf("\n在 Etherscan 查看交易:\nhttps://sepolia.etherscan.io/tx/%s\n", signedTx.Hash().Hex())
}
