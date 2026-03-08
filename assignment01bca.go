package assignment01bca

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"
)

type Block struct {
	Transaction  string
	Nonce        int
	PreviousHash string
	Hash         string
	Index        int
	Timestamp    int64
}

func CalculateHash(stringToHash string) string {
	hash := sha256.Sum256([]byte(stringToHash))
	return hex.EncodeToString(hash[:])
}

func NewBlock(transaction string, nonce int, previousHash string) *Block {
	return &Block{
		Transaction:  transaction,
		Nonce:        nonce,
		PreviousHash: previousHash,
	}
}

type Blockchain struct {
	Blocks []*Block
}

func (bc *Blockchain) AddBlock(transaction string, nonce int) {
	prevHash := ""
	idx := 0
	if len(bc.Blocks) > 0 {
		prevHash = bc.Blocks[len(bc.Blocks)-1].Hash
		idx = len(bc.Blocks)
	}
	block := NewBlock(transaction, nonce, prevHash)
	block.Index = idx
	block.Timestamp = time.Now().Unix()
	str := block.Transaction + strconv.Itoa(block.Nonce) + block.PreviousHash + strconv.Itoa(block.Index) + strconv.FormatInt(block.Timestamp, 10)
	block.Hash = CalculateHash(str)
	bc.Blocks = append(bc.Blocks, block)
}

func (bc *Blockchain) ListBlocks() {
	for i, b := range bc.Blocks {
		prevHash := b.PreviousHash
		if prevHash == "" {
			prevHash = "(genesis)"
		}
		fmt.Println("========================================")
		fmt.Printf("  BLOCK #%d\n", i)
		fmt.Println("========================================")
		fmt.Printf("  Transaction:   %s\n", b.Transaction)
		fmt.Printf("  Nonce:         %d\n", b.Nonce)
		fmt.Printf("  Previous Hash: %s\n", prevHash)
		fmt.Printf("  Hash:          %s\n", b.Hash)
		fmt.Printf("  Index:         %d\n", b.Index)
		fmt.Printf("  Timestamp:     %d\n", b.Timestamp)
		fmt.Println("========================================")
		fmt.Println("")
	}
}

func (bc *Blockchain) ChangeBlock(blockRef *Block, newTransaction string) {
	blockRef.Transaction = newTransaction
}

func (bc *Blockchain) VerifyChain() bool {
	for i, b := range bc.Blocks {
		prevHash := ""
		if i > 0 {
			prevHash = bc.Blocks[i-1].Hash
		}
		if b.PreviousHash != prevHash {
			return false
		}
		str := b.Transaction + strconv.Itoa(b.Nonce) + b.PreviousHash + strconv.Itoa(b.Index) + strconv.FormatInt(b.Timestamp, 10)
		expectedHash := CalculateHash(str)
		if b.Hash != expectedHash {
			return false
		}
	}
	return true
}
