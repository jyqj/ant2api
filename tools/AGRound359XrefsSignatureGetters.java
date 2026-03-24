//@category Analysis
// List xrefs/callers to signature-related getter functions.

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound359XrefsSignatureGetters extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round359_signature_getter_xrefs.txt";
    private static final long[] TARGETS = {
        0x10149a2e0L, // aiplatform content.Part.GetThoughtSignature
        0x100739130L, // codeium_common CompletionDelta.GetDeltaSignature
        0x10090fc70L, // api_server GetChatMessageResponse.GetDeltaSignature
        0x100739910L  // codeium_common ChatToolCall.GetThinkingSignature
    };

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            for (long t : TARGETS) {
                Address a = toAddr(t);
                Function f = fm.getFunctionAt(a);
                out.println("============================================================");
                out.printf("TARGET=0x%x%n", t);
                out.println("FUNCTION=" + (f == null ? "<none>" : f.getName(true)));
                Set<String> funcs = new LinkedHashSet<>();
                Reference[] refs = getReferencesTo(a);
                for (Reference ref : refs) {
                    if (monitor.isCancelled()) break;
                    Function from = fm.getFunctionContaining(ref.getFromAddress());
                    out.printf("REF from=%s type=%s func=%s%n",
                        ref.getFromAddress(), ref.getReferenceType(),
                        from == null ? "<none>" : from.getName(true));
                    if (from != null) funcs.add(from.getEntryPoint() + " " + from.getName(true));
                }
                out.println("-- UNIQUE FUNCTIONS --");
                for (String s : funcs) out.println(s);
            }
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
