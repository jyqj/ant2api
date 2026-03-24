//@category Analysis
//Find refs to wrapper array data blocks

import ghidra.app.decompiler.DecompInterface;
import ghidra.app.decompiler.DecompileResults;
import ghidra.app.script.GhidraScript;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.Function;
import ghidra.program.model.listing.FunctionManager;
import ghidra.program.model.listing.Instruction;
import ghidra.program.model.listing.Listing;
import ghidra.program.model.symbol.Reference;
import ghidra.program.model.symbol.ReferenceIterator;
import ghidra.program.model.symbol.ReferenceManager;
import java.io.FileWriter;
import java.io.PrintWriter;
import java.util.LinkedHashSet;
import java.util.Set;

public class AGRound156WrapperArrays extends GhidraScript {
  private static final String OUTPUT_FILE = "/tmp/ghidra_round156_wrapper_arrays.txt";
  private static final long[] TARGETS = {0x108c7af08L,0x108c7af18L,0x108c7b080L};
  @Override
  public void run() throws Exception {
    FunctionManager fm = currentProgram.getFunctionManager();
    ReferenceManager rm = currentProgram.getReferenceManager();
    Listing listing = currentProgram.getListing();
    DecompInterface decomp = new DecompInterface();
    decomp.openProgram(currentProgram);
    PrintWriter out = new PrintWriter(new FileWriter(OUTPUT_FILE));
    Set<Function> funcs = new LinkedHashSet<>();
    for (long t : TARGETS) {
      out.println("============================================================");
      out.println("TARGET=0x" + Long.toHexString(t));
      ReferenceIterator it = rm.getReferencesTo(toAddr(t));
      int c = 0;
      while (it.hasNext()) {
        Reference ref = it.next(); c++;
        Address from = ref.getFromAddress();
        Function f = fm.getFunctionContaining(from);
        Instruction ins = listing.getInstructionAt(from);
        out.println(from + " :: " + ref.getReferenceType() + " :: " + (f==null?"<no-func>":f.getName(true)) + " :: " + (ins==null?"<no-ins>":ins.toString()));
        if (f != null) funcs.add(f);
      }
      out.println("ref_count=" + c);
      out.println();
    }
    out.println("=== DECOMPILE ===");
    for (Function f : funcs) {
      out.println("------------------------------------------------------------");
      out.println("FUNCTION=" + f.getName(true));
      out.println("ADDR=" + f.getEntryPoint());
      DecompileResults res = decomp.decompileFunction(f, 90, monitor);
      if (res.decompileCompleted() && res.getDecompiledFunction() != null) out.println(res.getDecompiledFunction().getC());
      out.println();
    }
    out.close();
    decomp.dispose();
    println("Wrote " + OUTPUT_FILE);
  }
}
