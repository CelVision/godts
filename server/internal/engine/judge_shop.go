package engine

import "fmt"

const (
	MaxShopStackableQty = 99
	MaxShopSingleQty    = 20
)

// JudgeShopPurchase validates and clamps requested shop quantity and checks total cost against player money.
func JudgeShopPurchase(unitPrice, money, requestedQty int, mergeable bool) (qty int, totalPrice int, errMsg string) {
	qty = requestedQty
	if qty <= 0 {
		qty = 1
	}
	maxQty := MaxShopSingleQty
	if mergeable {
		maxQty = MaxShopStackableQty
	}
	if qty > maxQty {
		qty = maxQty
	}
	if unitPrice < 0 {
		unitPrice = 0
	}
	if qty > 0 && unitPrice > 0 && qty > (1<<30)/unitPrice {
		return qty, 0, "购买数量过大，总金额超出上限。"
	}
	totalPrice = unitPrice * qty
	if money < totalPrice {
		if qty == 1 {
			return qty, totalPrice, fmt.Sprintf("金钱不足，需要 %d 元（当前 %d 元）。", totalPrice, money)
		}
		return qty, totalPrice, fmt.Sprintf("金钱不足，购买 %d 件共需 %d 元（当前 %d 元）。", qty, totalPrice, money)
	}
	return qty, totalPrice, ""
}
