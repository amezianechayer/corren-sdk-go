package main

import (
	"fmt"
	"log"

	"github.com/amezianechayer/corren-sdk-go/corren"
)

func monetary(asset string, amount int) map[string]interface{} {
	return map[string]interface{}{"asset": asset, "amount": amount}
}

func main() {
	client := corren.NewClient("http://localhost:3068", "quickstart")

	// ── Créer le contrat ──────────────────────────────────────────────────────
	contract, err := client.CreateContract(corren.ShariaContract{
		ID:   "murabaha-sdk-test-go",
		Type: corren.Murabaha,
		Parties: map[string]string{
			"client": "@client:ali_meziane",
			"bank":   "@bank:barakah",
		},
		Terms: map[string]interface{}{
			"markup":            "15%",
			"asset_description": "Toyota Corolla 2024",
			"duration":          "48 months",
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Contract: %s → %s\n", contract.ID, contract.AaoifiFAS)
	client.SetContractStatus(contract.ID, corren.Active)

	// ── fund_account.farl — alimenter la banque ───────────────────────────────
	err = client.ExecuteFile("scripts/fund_account.farl", map[string]interface{}{
		"amount":  monetary("EUR.2", 200000000),
		"account": "@bank:barakah",
	}, "")
	if err != nil {
		log.Fatal("fund_account:", err)
	}
	fmt.Println("[fund_account.farl]       OK — @bank:barakah funded")

	// ── murabaha_purchase.farl — banque achète le bien ────────────────────────
	err = client.ExecuteFile("scripts/murabaha_purchase.farl", map[string]interface{}{
		"amount":   monetary("EUR.2", 200000000),
		"bank":     "@bank:barakah",
		"supplier": "@supplier:toyota_algerie",
	}, contract.ID)
	if err != nil {
		log.Fatal("murabaha_purchase:", err)
	}
	fmt.Println("[murabaha_purchase.farl]  OK — bank bought the asset")

	// ── murabaha_installment.farl — remboursement client ─────────────────────
	// D'abord alimenter le client
	client.ExecuteFile("scripts/fund_account.farl", map[string]interface{}{
		"amount":  monetary("EUR.2", 500000),
		"account": "@client:ali_meziane",
	}, "")

	err = client.ExecuteFile("scripts/murabaha_installment.farl", map[string]interface{}{
		"amount": monetary("EUR.2", 479167),
		"client": "@client:ali_meziane",
		"bank":   "@bank:barakah",
	}, contract.ID)
	if err != nil {
		log.Fatal("murabaha_installment:", err)
	}
	fmt.Println("[murabaha_installment.farl] OK — monthly payment done")

	// ── Certificats générés ───────────────────────────────────────────────────
	certs, _ := client.GetCertificates(contract.ID)
	fmt.Printf("%d certificate(s) issued\n", len(certs))
	for _, c := range certs {
		fmt.Printf("  hash: %s… txid: %d\n", c.ID[:16], c.TxID)
	}

	// ── NO_RIBA — bloqué par fund_account.farl vers @interest: ───────────────
	err = client.ExecuteFile("scripts/fund_account.farl", map[string]interface{}{
		"amount":  monetary("EUR.2", 1000),
		"account": "@interest:late_fee",
	}, "")
	if err != nil {
		fmt.Printf("[BLOCKED NO_RIBA] %v\n", err)
	}
}
