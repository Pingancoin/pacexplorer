package web

var translations = map[string]map[string]string{
	"en": {
		"address": "Address", "addresses": "Addresses", "avg_block_gap": "Avg block gap", "avg_tx_block": "Avg tx / block",
		"back_overview": "Back to overview", "balance": "Balance", "block": "Block", "block_hash": "Block Hash", "block_transactions_hint": "Every transaction ID included in this block.",
		"blocks": "Blocks", "coinbase": "Coinbase", "confirmations": "Confirmations", "destinations_values": "Destinations and values.",
		"difficulty": "Difficulty", "empty_addresses": "No addresses indexed yet.", "empty_block_txs": "This block has no indexed transactions.",
		"empty_blocks": "No blocks indexed yet.", "empty_history": "No history indexed for this address.", "empty_inputs": "No inputs.",
		"empty_outputs": "No outputs.", "empty_utxos": "No UTXOs indexed for this address.", "error_hint": "The explorer is still up. This page just could not resolve the requested chain object.",
		"explorer": "Explorer", "footer_brand": "Pingancoin explorer", "hash": "Hash", "height": "Height", "history": "History",
		"history_entries": "History Entries", "history_hint": "Received, sent, and net movement by transaction.", "index": "Index",
		"index_freshness": "Index freshness", "indexed_at": "Indexed at", "indexed_height": "Indexed Height", "inputs": "Inputs",
		"language": "Language", "latest_blocks": "Latest blocks", "latest_blocks_hint": "The indexed tip and the most recent chain activity.",
		"miner_reward": "Miner Reward", "net": "Net", "network": "Network", "next": "Next", "no": "no", "offline": "offline", "outputs": "Outputs",
		"page": "Page", "page_of": "of", "previous": "Previous", "received": "Received", "referenced_outputs": "Referenced previous outputs.",
		"reward": "Reward", "search": "Search", "search_placeholder": "Search height, block hash, txid, address, or label", "sent": "Sent",
		"snapshot": "Snapshot", "snapshot_hint": "Short-window activity signals from the indexed tip.", "spendable_outputs": "Spendable outputs",
		"spendable_outputs_hint": "Current UTXOs held by this address.", "subline": "Read-only chain view backed by pacdata",
		"time": "Time", "time_utc": "Time (UTC)", "tip": "Tip", "tip_age": "Tip age", "top_addresses": "Top addresses",
		"top_addresses_hint": "Current balances from the indexed snapshot.", "total_output": "Total Output", "transaction": "Transaction",
		"transactions": "Transactions", "tx": "Tx", "txs": "txs", "utxos": "UTXOs", "value": "Value", "vout": "Vout", "yes": "yes",
	},
	"zh-CN": {
		"address": "地址", "addresses": "地址数", "avg_block_gap": "平均出块间隔", "avg_tx_block": "平均每块交易数",
		"back_overview": "返回总览", "balance": "余额", "block": "区块", "block_hash": "区块哈希", "block_transactions_hint": "该区块包含的所有交易 ID。",
		"blocks": "区块数", "coinbase": "Coinbase", "confirmations": "确认数", "destinations_values": "输出目标和金额。",
		"difficulty": "难度", "empty_addresses": "还没有索引到地址。", "empty_block_txs": "该区块还没有索引到交易。",
		"empty_blocks": "还没有索引到区块。", "empty_history": "该地址还没有索引到历史记录。", "empty_inputs": "没有输入。",
		"empty_outputs": "没有输出。", "empty_utxos": "该地址还没有索引到 UTXO。", "error_hint": "区块浏览器仍在运行，但无法解析这个链上对象。",
		"explorer": "区块浏览器", "footer_brand": "Pingancoin 区块浏览器", "hash": "哈希", "height": "高度", "history": "历史",
		"history_entries": "历史记录数", "history_hint": "按交易展示收到、发送和净变化。", "index": "序号",
		"index_freshness": "索引新鲜度", "indexed_at": "索引时间", "indexed_height": "索引高度", "inputs": "输入",
		"language": "语言", "latest_blocks": "最新区块", "latest_blocks_hint": "当前索引高度和最近链上活动。",
		"miner_reward": "矿工奖励", "net": "净变化", "network": "网络", "next": "下一页", "no": "否", "offline": "离线", "outputs": "输出",
		"page": "第", "page_of": "页，共", "previous": "上一页", "received": "收到", "referenced_outputs": "引用的历史输出。",
		"reward": "奖励", "search": "搜索", "search_placeholder": "搜索高度、区块哈希、交易 ID、地址或标签", "sent": "发送",
		"snapshot": "快照", "snapshot_hint": "来自索引高度的短窗口活动信号。", "spendable_outputs": "可花费输出",
		"spendable_outputs_hint": "该地址当前持有的 UTXO。", "subline": "由 pacdata 支撑的只读链上视图",
		"time": "时间", "time_utc": "时间 (UTC)", "tip": "链尖", "tip_age": "链尖时间", "top_addresses": "地址排行",
		"top_addresses_hint": "当前索引快照中的余额排行。", "total_output": "总输出", "transaction": "交易",
		"transactions": "交易数", "tx": "交易", "txs": "笔交易", "utxos": "UTXO", "value": "金额", "vout": "输出序号", "yes": "是",
	},
	"ja": {
		"address": "アドレス", "addresses": "アドレス数", "avg_block_gap": "平均ブロック間隔", "avg_tx_block": "平均Tx/ブロック",
		"back_overview": "概要に戻る", "balance": "残高", "block": "ブロック", "block_hash": "ブロックハッシュ", "block_transactions_hint": "このブロックに含まれるすべての取引 ID。",
		"blocks": "ブロック数", "coinbase": "Coinbase", "confirmations": "承認数", "destinations_values": "送信先と金額。",
		"difficulty": "難易度", "empty_addresses": "インデックス済みアドレスはまだありません。", "empty_block_txs": "このブロックにはインデックス済み取引がありません。",
		"empty_blocks": "インデックス済みブロックはまだありません。", "empty_history": "このアドレスの履歴はまだありません。", "empty_inputs": "入力はありません。",
		"empty_outputs": "出力はありません。", "empty_utxos": "このアドレスの UTXO はまだありません。", "error_hint": "エクスプローラーは稼働中ですが、このチェーン上のオブジェクトを解決できませんでした。",
		"explorer": "エクスプローラー", "footer_brand": "Pingancoin エクスプローラー", "hash": "ハッシュ", "height": "高さ", "history": "履歴",
		"history_entries": "履歴件数", "history_hint": "取引ごとの受取、送金、純変動。", "index": "番号",
		"index_freshness": "インデックス鮮度", "indexed_at": "インデックス時刻", "indexed_height": "インデックス高さ", "inputs": "入力",
		"language": "言語", "latest_blocks": "最新ブロック", "latest_blocks_hint": "インデックス先端と最近のチェーン活動。",
		"miner_reward": "マイナー報酬", "net": "純変動", "network": "ネットワーク", "next": "次へ", "no": "いいえ", "offline": "オフライン", "outputs": "出力",
		"page": "ページ", "page_of": "/", "previous": "前へ", "received": "受取", "referenced_outputs": "参照された過去の出力。",
		"reward": "報酬", "search": "検索", "search_placeholder": "高さ、ブロックハッシュ、TxID、アドレス、ラベルを検索", "sent": "送金",
		"snapshot": "スナップショット", "snapshot_hint": "インデックス先端からの短期アクティビティ指標。", "spendable_outputs": "使用可能な出力",
		"spendable_outputs_hint": "このアドレスが保持する現在の UTXO。", "subline": "pacdata による読み取り専用チェーンビュー",
		"time": "時刻", "time_utc": "時刻 (UTC)", "tip": "先端", "tip_age": "先端の経過時間", "top_addresses": "上位アドレス",
		"top_addresses_hint": "インデックス済みスナップショットの現在残高。", "total_output": "総出力", "transaction": "取引",
		"transactions": "取引数", "tx": "Tx", "txs": "件のTx", "utxos": "UTXO", "value": "金額", "vout": "Vout", "yes": "はい",
	},
	"ko": {
		"address": "주소", "addresses": "주소 수", "avg_block_gap": "평균 블록 간격", "avg_tx_block": "블록당 평균 거래",
		"back_overview": "개요로 돌아가기", "balance": "잔액", "block": "블록", "block_hash": "블록 해시", "block_transactions_hint": "이 블록에 포함된 모든 거래 ID.",
		"blocks": "블록 수", "coinbase": "Coinbase", "confirmations": "확인 수", "destinations_values": "출력 대상과 금액.",
		"difficulty": "난이도", "empty_addresses": "아직 인덱싱된 주소가 없습니다.", "empty_block_txs": "이 블록에는 인덱싱된 거래가 없습니다.",
		"empty_blocks": "아직 인덱싱된 블록이 없습니다.", "empty_history": "이 주소의 기록이 아직 없습니다.", "empty_inputs": "입력이 없습니다.",
		"empty_outputs": "출력이 없습니다.", "empty_utxos": "이 주소의 UTXO가 아직 없습니다.", "error_hint": "탐색기는 실행 중이지만 요청한 체인 객체를 찾을 수 없습니다.",
		"explorer": "탐색기", "footer_brand": "Pingancoin 탐색기", "hash": "해시", "height": "높이", "history": "기록",
		"history_entries": "기록 수", "history_hint": "거래별 수신, 송신, 순변동.", "index": "번호",
		"index_freshness": "인덱스 최신도", "indexed_at": "인덱싱 시간", "indexed_height": "인덱싱 높이", "inputs": "입력",
		"language": "언어", "latest_blocks": "최신 블록", "latest_blocks_hint": "인덱싱된 팁과 최근 체인 활동.",
		"miner_reward": "채굴자 보상", "net": "순변동", "network": "네트워크", "next": "다음", "no": "아니요", "offline": "오프라인", "outputs": "출력",
		"page": "페이지", "page_of": "/", "previous": "이전", "received": "받음", "referenced_outputs": "참조된 이전 출력.",
		"reward": "보상", "search": "검색", "search_placeholder": "높이, 블록 해시, TxID, 주소 또는 라벨 검색", "sent": "보냄",
		"snapshot": "스냅샷", "snapshot_hint": "인덱싱된 팁 기준의 단기 활동 신호.", "spendable_outputs": "사용 가능한 출력",
		"spendable_outputs_hint": "이 주소가 보유한 현재 UTXO.", "subline": "pacdata 기반 읽기 전용 체인 보기",
		"time": "시간", "time_utc": "시간 (UTC)", "tip": "팁", "tip_age": "팁 경과 시간", "top_addresses": "상위 주소",
		"top_addresses_hint": "인덱싱된 스냅샷의 현재 잔액.", "total_output": "총 출력", "transaction": "거래",
		"transactions": "거래 수", "tx": "Tx", "txs": "건 거래", "utxos": "UTXO", "value": "금액", "vout": "Vout", "yes": "예",
	},
}

func translate(lang string, key string) string {
	if values, ok := translations[lang]; ok {
		if value, ok := values[key]; ok {
			return value
		}
	}
	if value, ok := translations["en"][key]; ok {
		return value
	}
	return key
}
