package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"math/big"
	"os"
	"time"

	"counter_contract/bindings"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/ethclient/simulated"
)

func getEnvOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// mineFunc 在发送交易后调用，等待区块确认
type mineFunc func(tx *types.Transaction) (*types.Receipt, error)

func main() {
	if os.Getenv("LOCAL") == "true" {
		runLocal()
	} else {
		runRemote()
	}
}

func runLocal() {
	fmt.Println("===== 本地模拟网络 (SimulatedBackend) =====")

	// 生成临时账户
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		fmt.Printf("生成密钥失败: %v\n", err)
		os.Exit(1)
	}
	fromAddr := crypto.PubkeyToAddress(*privateKey.Public().(*ecdsa.PublicKey))
	fmt.Printf("测试账户地址: %s\n", fromAddr.Hex())

	genesis := types.GenesisAlloc{
		fromAddr: {Balance: new(big.Int).Mul(big.NewInt(10), big.NewInt(1e18))},
	}
	sim := simulated.NewBackend(genesis)
	defer sim.Close()

	client := sim.Client()
	chainID, _ := client.ChainID(context.Background())
	fmt.Printf("Chain ID: %s\n", chainID.String())

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		fmt.Printf("创建签名器失败: %v\n", err)
		os.Exit(1)
	}

	mine := func(tx *types.Transaction) (*types.Receipt, error) {
		sim.Commit()
		return client.TransactionReceipt(context.Background(), tx.Hash())
	}

	runContract(client, auth, chainID, mine, false)
}

func runRemote() {
	rpcURL := getEnvOrDefault("INFURA_URL", "http://127.0.0.1:8545")
	rawKey := os.Getenv("PRIVATE_KEY")
	if rawKey == "" {
		fmt.Println("错误: 请设置环境变量 PRIVATE_KEY")
		os.Exit(1)
	}

	fmt.Printf("===== 连接远程节点: %s =====\n", rpcURL)
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		fmt.Printf("连接失败: %v\n", err)
		os.Exit(1)
	}
	defer client.Close()

	chainID, err := client.ChainID(context.Background())
	if err != nil {
		fmt.Printf("获取 chainID 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Chain ID: %s\n", chainID.String())

	privateKey, err := crypto.HexToECDSA(rawKey)
	if err != nil {
		fmt.Printf("解析私钥失败: %v\n", err)
		os.Exit(1)
	}
	fromAddr := crypto.PubkeyToAddress(*privateKey.Public().(*ecdsa.PublicKey))
	fmt.Printf("钱包地址: %s\n", fromAddr.Hex())

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		fmt.Printf("创建签名器失败: %v\n", err)
		os.Exit(1)
	}

	// 远程模式：等待交易上链
	mine := func(tx *types.Transaction) (*types.Receipt, error) {
		fmt.Println("等待交易确认...")
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		return bind.WaitMined(ctx, client, tx)
	}

	isSepolia := chainID.Cmp(big.NewInt(11155111)) == 0
	runContract(client, auth, chainID, mine, isSepolia)
}

type ethClient interface {
	bind.ContractBackend
}

func runContract(client ethClient, auth *bind.TransactOpts, chainID *big.Int, mine mineFunc, showEtherscan bool) {
	var (
		contractAddr common.Address
		counter      *bindings.Counter
		err          error
	)

	if addr := os.Getenv("CONTRACT_ADDRESS"); addr != "" {
		contractAddr = common.HexToAddress(addr)
		counter, err = bindings.NewCounter(contractAddr, client)
		if err != nil {
			fmt.Printf("绑定合约失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("\n===== 绑定已有合约 =====\n")
		fmt.Printf("合约地址: %s\n", contractAddr.Hex())
	} else {
		fmt.Printf("\n===== 部署 Counter 合约 =====\n")
		var deployTx *types.Transaction
		contractAddr, deployTx, counter, err = bindings.DeployCounter(auth, client, big.NewInt(0))
		if err != nil {
			fmt.Printf("部署合约失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("部署交易哈希: %s\n", deployTx.Hash().Hex())
		fmt.Printf("合约地址: %s\n", contractAddr.Hex())

		if _, err = mine(deployTx); err != nil {
			fmt.Printf("等待部署确认失败: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("合约部署成功！")
	}

	// 读取初始值
	fmt.Printf("\n===== 调用 getCount() =====\n")
	countBefore, err := counter.GetCount(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		fmt.Printf("读取计数失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("计数值 (increment 前): %s\n", countBefore.String())

	// 调用 increment
	fmt.Printf("\n===== 调用 increment() =====\n")
	tx, err := counter.Increment(auth)
	if err != nil {
		fmt.Printf("调用 increment 失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("交易哈希: %s\n", tx.Hash().Hex())

	receipt, err := mine(tx)
	if err != nil {
		fmt.Printf("等待交易确认失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("已确认，区块号: %s，Gas 消耗: %d\n", receipt.BlockNumber.String(), receipt.GasUsed)

	// 读取更新后的值
	fmt.Printf("\n===== 再次调用 getCount() =====\n")
	countAfter, err := counter.GetCount(&bind.CallOpts{Context: context.Background()})
	if err != nil {
		fmt.Printf("读取计数失败: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("计数值 (increment 后): %s\n", countAfter.String())

	fmt.Printf("\n===== 执行结果汇总 =====\n")
	fmt.Printf("合约地址       : %s\n", contractAddr.Hex())
	fmt.Printf("increment 前   : %s\n", countBefore.String())
	fmt.Printf("increment 后   : %s\n", countAfter.String())
	if showEtherscan {
		fmt.Printf("increment 交易 : https://sepolia.etherscan.io/tx/%s\n", tx.Hash().Hex())
	} else {
		fmt.Printf("increment 交易 : %s\n", tx.Hash().Hex())
	}
}
