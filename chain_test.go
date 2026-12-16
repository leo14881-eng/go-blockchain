package main

import "testing"

// 正常挖出的链必须校验通过
func TestValidChain(t *testing.T) {
	bc := NewBlockchain()
	bc.AddBlock("张三转给李四 5个 BTC")
	bc.AddBlock("李四转给王五 10个BTC")
	if !bc.IsValid() {
		t.Fatal("未篡改的链应当合法")
	}
	for i, b := range bc.Blocks {
		if !NewProofOfWork(b).Validate() {
			t.Fatalf("区块 %d 的工作量证明应当有效", i)
		}
	}
}

// 篡改数据、篡改哈希、断开链接都必须被发现
func TestTamperDetected(t *testing.T) {
	cases := map[string]func(bc *Blockchain){
		"改数据":   func(bc *Blockchain) { bc.Blocks[1].Data = "张三转给李四 500个 BTC" },
		"改哈希":   func(bc *Blockchain) { bc.Blocks[1].Hash = "0000deadbeef" },
		"改前块哈希": func(bc *Blockchain) { bc.Blocks[2].PrevHash = bc.Blocks[0].Hash },
		"改创世数据": func(bc *Blockchain) { bc.Blocks[0].Data = "假创世" },
	}
	for name, tamper := range cases {
		bc := NewBlockchain()
		bc.AddBlock("a")
		bc.AddBlock("b")
		tamper(bc)
		if bc.IsValid() {
			t.Errorf("%s: 篡改后的链不应合法", name)
		}
	}
}

// 回归:字段直接拼接时,Timestamp=1/Data="23x" 与 Timestamp=12/Data="3x"
// 哈希输入相同,同时篡改两个字段可以骗过校验
func TestFieldBoundaryCollisionDetected(t *testing.T) {
	b := &Block{Timestamp: 1, Data: "23x", PrevHash: ""}
	b.Nonce, b.Hash = NewProofOfWork(b).Run()
	if !NewProofOfWork(b).Validate() {
		t.Fatal("刚挖出的块应当有效")
	}
	forged := &Block{Timestamp: 12, Data: "3x", PrevHash: "", Nonce: b.Nonce, Hash: b.Hash}
	if NewProofOfWork(forged).Validate() {
		t.Fatal("同时篡改时间戳和数据后不应通过校验")
	}
}

// 空链不能 panic,且应判为不合法
func TestEmptyChainIsInvalid(t *testing.T) {
	if (&Blockchain{}).IsValid() {
		t.Fatal("空链不应合法")
	}
}

// 创世区块必须没有前块哈希
func TestGenesisMustHaveEmptyPrevHash(t *testing.T) {
	b := &Block{Timestamp: 1, Data: "x", PrevHash: "abc"}
	b.Nonce, b.Hash = NewProofOfWork(b).Run()
	bc := &Blockchain{Blocks: []*Block{b}}
	if bc.IsValid() {
		t.Fatal("PrevHash 非空的创世区块不应合法")
	}
}
