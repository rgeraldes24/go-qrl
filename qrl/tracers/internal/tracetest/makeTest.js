// makeTest generates a test for the configured tracer by running
// a prestate reassembled and a call trace run, assembling all the
// gathered information into a test case.
var makeTest = function(tx, traceConfig) {
    // Generate the genesis block from the block, transaction and prestate data
    var block   = qrl.getBlock(qrl.getTransaction(tx).blockHash);
    var genesis = qrl.getBlock(block.parentHash);

    delete genesis.gasUsed;
    delete genesis.logsBloom;
    delete genesis.parentHash;
    delete genesis.receiptsRoot;
    delete genesis.size;
    delete genesis.transactions;
    delete genesis.transactionsRoot;

    genesis.gasLimit  = genesis.gasLimit.toString();
    genesis.number    = genesis.number.toString();
    genesis.timestamp = genesis.timestamp.toString();

    genesis.alloc = debug.traceTransaction(tx, {tracer: "prestateTracer"});
    for (var key in genesis.alloc) {
        var nonce = genesis.alloc[key].nonce;
        if (nonce) {
            genesis.alloc[key].nonce = nonce.toString();
        }
    }
    genesis.config = admin.nodeInfo.protocols.qrl.config;

    // Generate the call trace and produce the test input
    var result = debug.traceTransaction(tx, traceConfig);
    delete result.time;

    console.log(JSON.stringify({
        genesis: genesis,
        context: {
            number:     block.number.toString(),
            timestamp:  block.timestamp.toString(),
            gasLimit:   block.gasLimit.toString(),
            miner:      block.miner,
        },
        input:  qrl.getRawTransaction(tx),
        result: result,
    }, null, 2));
}