//@category Analysis
// Dump CortexStepSource enum helpers and StepToJudgeString source blacklist globals

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.mem.Memory;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceManager;
import ghidra.program.model.symbol.Symbol;
import ghidra.program.model.symbol.SymbolTable;
import java.io.FileWriter;
import java.io.PrintWriter;

public class AGRound333DumpStepSourceInfo extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round333_step_source_info.txt";
    private static final long BLACKLIST_PTR = 0x108e22bf0L;
    private static final long BLACKLIST_LEN = 0x108e22bf8L;
    private static final String[] FUNCS = {
        "google3_third_party_jetski_cortex_pb_cortex_go_proto.CortexStepSource.String",
        "google3_third_party_jetski_cortex_pb_cortex_go_proto._ptr_CortexStepSource_.String",
        "google3_third_party_jetski_cortex_pb_cortex_go_proto.CortexStepSource.Descriptor",
        "google3_third_party_jetski_cortex_pb_cortex_go_proto.CortexStepSource.Type"
    };

    @Override
    public void run() throws Exception {
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        Memory mem = currentProgram.getMemory();
        SymbolTable st = currentProgram.getSymbolTable();
        ReferenceManager rm = currentProgram.getReferenceManager();
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);

        out.println("=== BLACKLIST GLOBALS ===");
        dumpAddr(out, st, rm, BLACKLIST_PTR);
        dumpAddr(out, st, rm, BLACKLIST_LEN);

        long arrPtr = mem.getLong(toAddr(BLACKLIST_PTR));
        long count = mem.getLong(toAddr(BLACKLIST_LEN));
        out.println(String.format("blacklist_data_ptr=0x%x", arrPtr));
        out.println(String.format("blacklist_count=%d", count));
        for (int i = 0; i < count && i < 16; i++) {
            int value = mem.getInt(toAddr(arrPtr + i * 4L));
            out.println(String.format("blacklist[%d]=%d (0x%x)", i, value, value));
        }
        out.println();

        out.println("=== DECOMPILE ENUM HELPERS ===");
        for (String name : FUNCS) {
            out.println("------------------------------------------------------------");
            out.println("TARGET=" + name);
            java.util.List<ghidra.program.model.listing.Function> funcs = getGlobalFunctions(name);
            if (funcs == null || funcs.isEmpty()) {
                out.println("[NOT FOUND]");
                continue;
            }
            ghidra.program.model.listing.Function f = funcs.get(0);
            out.println("ENTRY=" + f.getEntryPoint());
            DecompileResults res = decomp.decompileFunction(f, 90, monitor);
            if (res.decompileCompleted() && res.getDecompiledFunction() != null) {
                out.println(res.getDecompiledFunction().getC());
            } else {
                out.println("[DECOMPILATION FAILED]");
            }
            out.println();
        }

        out.close();
        decomp.dispose();
        println("Wrote " + OUTPUT_FILE);
    }

    private void dumpAddr(PrintWriter out, SymbolTable st, ReferenceManager rm, long addrVal) {
        Address addr = toAddr(addrVal);
        Symbol sym = st.getPrimarySymbol(addr);
        out.println(String.format("ADDR=0x%x %s SYMBOL=%s", addrVal, addr,
            sym == null ? "<none>" : sym.getName(true)));
        for (Reference ref : rm.getReferencesTo(addr)) {
            out.println("  REF " + ref.getFromAddress() + " :: " + ref.getReferenceType());
        }
    }
}
