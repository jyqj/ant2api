//@category Analysis
//Decompile ActiveNode updateActivityHistory and nearby helpers

import ghidra.app.script.GhidraScript;
import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionIterator;
import ghidra.program.model.listing.FunctionManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashMap;
import java.util.Map;

public class AGRound139ActiveNodeHistory extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round139_active_node_history.txt";
    private static final String[] TARGETS = {
        "google3_third_party_jetski_language_server_context_module_change_event_change_event._ptr_ActiveNodeChangeHandler_.updateActivityHistory",
        "google3_third_party_jetski_context_module_pb_context_module_go_proto._ptr_ContextChangeEvent_.GetContextRefreshReason",
        "google3_third_party_jetski_context_module_pb_context_module_go_proto._ptr_ContextChangeActiveNode_.GetActiveNode",
        "google3_third_party_jetski_context_module_pb_context_module_go_proto._ptr_ContextChangeActiveNode_.GetDocument",
        "google3_third_party_jetski_context_module_pb_context_module_go_proto._ptr_ContextChangeActiveNode_.GetActualNodeChange"
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Map<String, Function> exact = new LinkedHashMap<>();
        FunctionIterator it = fm.getFunctions(true);
        while (it.hasNext()) {
            Function f = it.next();
            exact.put(f.getName(true), f);
        }
        DecompInterface decomp = new DecompInterface();
        decomp.openProgram(currentProgram);
        PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
        for (String name : TARGETS) {
            out.println("===== TARGET " + name + " =====");
            Function func = exact.get(name);
            if (func == null) {
                out.println("NOT FOUND\n");
                continue;
            }
            out.println("ADDR=" + func.getEntryPoint());
            out.println("SIZE=" + func.getBody().getNumAddresses());
            DecompileResults res = decomp.decompileFunction(func, 120, monitor);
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
}
