//@category Analysis
// List functions referencing DAT_108bd9620 (GetChatMessageResponse runtime type candidate).

import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.symbol.Reference;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound365RefsGetChatMessageResponseType extends GhidraScript {
    private static final String OUTPUT_FILE = "/tmp/ghidra_round365_getchatmessage_response_type_refs.txt";
    private static final long TARGET = 0x108bd9620L;

    @Override
    public void run() throws Exception {
        FunctionManager fm = currentProgram.getFunctionManager();
        Address a = toAddr(TARGET);
        try (PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE))) {
            out.printf("TARGET=0x%x%n", TARGET);
            Set<String> funcs = new LinkedHashSet<>();
            for (Reference ref : getReferencesTo(a)) {
                Function from = fm.getFunctionContaining(ref.getFromAddress());
                out.printf("REF from=%s type=%s func=%s%n",
                    ref.getFromAddress(), ref.getReferenceType(),
                    from == null ? "<none>" : from.getName(true));
                if (from != null) funcs.add(from.getEntryPoint() + " " + from.getName(true));
            }
            out.println("-- UNIQUE FUNCTIONS --");
            for (String s : funcs) out.println(s);
        }
        println("Wrote " + OUTPUT_FILE);
    }
}
