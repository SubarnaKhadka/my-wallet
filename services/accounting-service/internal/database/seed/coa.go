package seed

import (
	"my-wallet/services/accounting-service/internal/model"

	"gorm.io/gorm"
)

func SeedStaticCOA(db *gorm.DB) error {
	// ------------------  ASSETS  ------------------------------
	assets := model.Account{Name: "ASSETS", Code: "1000", Type: model.Asset, IsLeafNode: false}
	db.Where(model.Account{Code: "1000"}).Attrs(assets).FirstOrCreate(&assets)

	cashBank := model.Account{Name: "CASH & BANK", Code: "1100", Type: model.Asset, ParentID: &assets.ID, IsLeafNode: false}
	db.Where(model.Account{Code: "1100"}).Attrs(cashBank).FirstOrCreate(&cashBank)

	nostros := []model.Account{
		/* Main settlement Account */
		{Name: "NRB NOSTRO", Code: "1110", Type: model.Asset, ParentID: &cashBank.ID, IsLeafNode: true},
		// Transit account from ewallet and bank
		{Name: "ESEWA NOSTRO", Code: "1120", Type: model.Asset, ParentID: &cashBank.ID, IsLeafNode: true},
		{Name: "KHALTI NOSTRO", Code: "1130", Type: model.Asset, ParentID: &cashBank.ID, IsLeafNode: true},
		{Name: "IME PAY NOSTRO", Code: "1140", Type: model.Asset, ParentID: &cashBank.ID, IsLeafNode: true},
		{Name: "NABIL BANK LIMITED NOSTRO", Code: "1150", Type: model.Asset, ParentID: &cashBank.ID, IsLeafNode: true},
	}

	for _, acc := range nostros {
		db.Where(model.Account{Code: acc.Code}).Attrs(acc).FirstOrCreate(&acc)
	}

	platformReceivables := model.Account{Name: "PLATFORM RECEIVABLES", Code: "1200", Type: model.Asset, ParentID: &assets.ID, IsLeafNode: false}
	db.Where(model.Account{Code: "1200"}).Attrs(platformReceivables).FirstOrCreate(&platformReceivables)

	/* This represents money the platform can claim from merchants.
	* Example: A merchant sells a service via our platform;
	* we hold the payment until settlement.
	 */
	merchantPayables := model.Account{Name: "MERCHANT PAYABLES", Code: "1210", Type: model.Asset, ParentID: &platformReceivables.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "1210"}).Attrs(merchantPayables).FirstOrCreate(&merchantPayables)

	/* Internal Advances are essentially temporary claims or assets our platform
	* has given out internally(money already spent but expected back)
	* Example: Advance Refunds, Pre-funding payments to parteners/merchants, Staff or operational advances
	 */
	internalAdvances := model.Account{Name: "INTERNAL ADVANCES", Code: "1220", Type: model.Asset, ParentID: &platformReceivables.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "1220"}).Attrs(internalAdvances).FirstOrCreate(&internalAdvances)

	// ---------------  LIABILITIES  ----------------------------------------
	liabilities := model.Account{Name: "LIABILITIES", Code: "2000", Type: model.Liability, IsLeafNode: false}
	db.Where(model.Account{Code: "2000"}).Attrs(liabilities).FirstOrCreate(&liabilities)

	customerWallets := model.Account{Name: "CUSTOMER WALLETS", Code: "2100", Type: model.Liability, ParentID: &liabilities.ID, IsLeafNode: false}
	db.Where(model.Account{Code: "2100"}).Attrs(customerWallets).FirstOrCreate(&customerWallets)

	/* Funds that the customer can immediately use for transfers or withdrawals */
	available := model.Account{Name: "AVAILABLE", Code: "2110", Type: model.Liability, ParentID: &customerWallets.ID, IsLeafNode: false}

	/* Funds that are temporarily reserved and cannot be used yet.
	* Funds are put on hold until the transaction is processed.
	 */
	held := model.Account{Name: "HELD / BLOCKED", Code: "2120", Type: model.Liability, ParentID: &customerWallets.ID, IsLeafNode: false}

	/* Funds that are not yet confirmed by the bank or payment gateway.
	* Usually occurs in top-ups or incoming transfers(not yet received / confirmed by external source).
	 */
	pending := model.Account{Name: "PENDING / UNCLEARED", Code: "2130", Type: model.Liability, ParentID: &customerWallets.ID, IsLeafNode: false}

	db.Where(model.Account{Code: available.Code}).Attrs(available).FirstOrCreate(&available)
	db.Where(model.Account{Code: held.Code}).Attrs(held).FirstOrCreate(&held)
	db.Where(model.Account{Code: pending.Code}).Attrs(pending).FirstOrCreate(&pending)

	/* This is a temporary holding account for funds that are not yet cleared
	* for customer use or not yet settled with banks/partners.
	* Think of it as a “middle zone” for money that our platform holds
	* but doesn’t belong to us yet, and isn’t ready to go to customer wallets.
	* We can’t credit the customer’s AVAILABLE balance yet
	 */
	escrow := model.Account{Name: "ESCROW / SUSPENSE", Code: "2200", Type: model.Liability, ParentID: &liabilities.ID, IsLeafNode: false}
	db.Where(model.Account{Code: escrow.Code}).Attrs(escrow).FirstOrCreate(&escrow)

	/* Funds specifically held in NRB accounts (or any central bank escrow) waiting to be settled. */
	nrbEscrow := model.Account{Name: "NRB ESCROW", Code: "2210", Type: model.Liability, ParentID: &escrow.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "2210"}).Attrs(nrbEscrow).FirstOrCreate(&nrbEscrow)

	/* Funds in third-party settlement accounts, like e-wallet partners (eSewa, Khalti) or clearing houses. */
	settlementEscrow := model.Account{Name: "SETTLEMENT ESCROW", Code: "2220", Type: model.Liability, ParentID: &escrow.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "2220"}).Attrs(settlementEscrow).FirstOrCreate(&settlementEscrow)

	// ---------------------------------  EQUITY ------------------------------------------
	equity := model.Account{Name: "EQUITY", Code: "3000", Type: model.Equity, IsLeafNode: false}
	db.Where(model.Account{Code: "3000"}).Attrs(equity).FirstOrCreate(&equity)
	retainedEarnings := model.Account{
		Name: "RETAINED EARNINGS",
		Code: "3100", Type: model.Equity,
		ParentID: &equity.ID,
	}
	db.Where(model.Account{Code: "3100"}).Attrs(retainedEarnings).FirstOrCreate(&retainedEarnings)

	// --------------------- INCOME-------------------------------------------
	income := model.Account{Name: "INCOME", Code: "4000", Type: model.Income, IsLeafNode: false}
	db.Where(model.Account{Code: "4000"}).Attrs(income).FirstOrCreate(&income)

	/* This tracks fees your platform charges users for operations.
	* Example Topup/Transfer/Withdrawal fee
	 */
	platformFees := model.Account{Name: "PLATFORM FEES", Code: "4100", Type: model.Income, ParentID: &income.ID, IsLeafNode: false}

	/* This tracks commissions earned from third-party integrations or merchants.
	* Example: Commission from a merchant when a user pays a bill via our platform
	 */
	commissions := model.Account{Name: "COMMISSIONS", Code: "4200", Type: model.Income, ParentID: &income.ID, IsLeafNode: false}
	db.Where(model.Account{Code: platformFees.Code}).Attrs(platformFees).FirstOrCreate(&platformFees)
	db.Where(model.Account{Code: commissions.Code}).Attrs(commissions).FirstOrCreate(&commissions)

	withdrawalFees := model.Account{Name: "WITHDRAWAL FEES", Code: "4110", Type: model.Income, ParentID: &platformFees.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "4110"}).Attrs(withdrawalFees).FirstOrCreate(&withdrawalFees)
	topupFees := model.Account{Name: "TOPUP FEES", Code: "4120", Type: model.Income, ParentID: &platformFees.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "4120"}).Attrs(topupFees).FirstOrCreate(&topupFees)

	/* Tracks commissions earned directly from merchants for transactions processed via your wallet.
	* Example: Customer pays NPR 500 to a merchant through our platform;
	* our platform earns 5% commission = NPR 25
	 */
	merchantCommission := model.Account{Name: "MERCHANT COMMISSION", Code: "4210", Type: model.Income, ParentID: &commissions.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "4210"}).Attrs(merchantCommission).FirstOrCreate(&merchantCommission)

	/* Tracks fees or commissions from partners or affiliates.
	* Example: A partner promotes your wallet and you earn a fixed fee
	* or % commission when a customer tops up via that partner link.
	 */
	partnerFees := model.Account{Name: "PARTNER FEES", Code: "4220", Type: model.Income, ParentID: &commissions.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "4220"}).Attrs(partnerFees).FirstOrCreate(&partnerFees)

	// ----------------------------------- EXPENSES----------------------------------------------------------------------------
	expenses := model.Account{Name: "EXPENSES", Code: "5000", Type: model.Expense, IsLeafNode: false}
	db.Where(model.Account{Code: "5000"}).Attrs(expenses).FirstOrCreate(&expenses)

	/*This tracks fees our platform pays to payment gateways like eSewa, Khalti, IME Pay, or banks for processing transactions. */
	gatewayFees := model.Account{Name: "GATEWAY FEES", Code: "5100", Type: model.Expense, ParentID: &expenses.ID, IsLeafNode: false}

	/* Tracks general platform operational expenses. */
	operational := model.Account{Name: "OPERATIONAL COSTS", Code: "5200", Type: model.Expense, ParentID: &expenses.ID, IsLeafNode: false}
	db.Where(model.Account{Code: gatewayFees.Code}).Attrs(gatewayFees).FirstOrCreate(&gatewayFees)
	db.Where(model.Account{Code: operational.Code}).Attrs(operational).FirstOrCreate(&operational)

	esewaFee := model.Account{Name: "ESEWA FEE", Code: "5110", Type: model.Expense, ParentID: &gatewayFees.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "5110"}).Attrs(esewaFee).FirstOrCreate(&esewaFee)
	khaltiFee := model.Account{Name: "KHALTI FEE", Code: "5120", Type: model.Expense, ParentID: &gatewayFees.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "5120"}).Attrs(khaltiFee).FirstOrCreate(&khaltiFee)
	imePayFee := model.Account{Name: "IME PAY FEE", Code: "5130", Type: model.Expense, ParentID: &gatewayFees.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "5130"}).Attrs(imePayFee).FirstOrCreate(&imePayFee)

	staffCost := model.Account{Name: "STAFF COST", Code: "5210", Type: model.Expense, ParentID: &operational.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "5210"}).Attrs(staffCost).FirstOrCreate(&staffCost)
	technologyCost := model.Account{Name: "TECHNOLOGY COST", Code: "5220", Type: model.Expense, ParentID: &operational.ID, IsLeafNode: true}
	db.Where(model.Account{Code: "5220"}).Attrs(technologyCost).FirstOrCreate(&technologyCost)

	return nil
}
