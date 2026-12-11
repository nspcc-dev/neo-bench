package internal

import (
	"slices"

	"github.com/nspcc-dev/neo-go/pkg/config/netmode"
	"github.com/nspcc-dev/neo-go/pkg/core/transaction"
	"github.com/nspcc-dev/neo-go/pkg/crypto/hash"
	"github.com/nspcc-dev/neo-go/pkg/crypto/keys"
	"github.com/nspcc-dev/neo-go/pkg/io"
	"github.com/nspcc-dev/neo-go/pkg/smartcontract"
	"github.com/nspcc-dev/neo-go/pkg/util"
	"github.com/nspcc-dev/neo-go/pkg/vm/emit"
)

type signer struct {
	m      int
	script []byte
	addr   util.Uint160
	privs  []*keys.PrivateKey
	pubs   keys.PublicKeys
}

func newSigner(m int, privs ...*keys.PrivateKey) (*signer, error) {
	c := signer{m: m, privs: slices.Clone(privs)}
	slices.SortFunc(c.privs, func(a, b *keys.PrivateKey) int {
		return a.PublicKey().Cmp(b.PublicKey())
	})
	for _, priv := range c.privs {
		c.pubs = append(c.pubs, priv.PublicKey())
	}
	var err error
	c.script, err = smartcontract.CreateMultiSigRedeemScript(m, c.pubs)
	if err != nil {
		return nil, err
	}

	c.addr = hash.Hash160(c.script)
	return &c, nil
}

func (c *signer) signTx(txs ...*transaction.Transaction) {
	for _, tx := range txs {
		tx.Scripts = []transaction.Witness{{
			InvocationScript:   c.sign(tx),
			VerificationScript: c.script,
		}}
	}
}

func (c *signer) sign(item hash.Hashable) []byte {
	h := hash.NetSha256(uint32(netmode.PrivNet), item)
	buf := io.NewBufBinWriter()
	for _, priv := range c.privs[:c.m] {
		s := priv.SignHash(h)
		if len(s) != 64 {
			panic("wrong signature length")
		}
		emit.Bytes(buf.BinWriter, s)
	}
	return buf.Bytes()
}
