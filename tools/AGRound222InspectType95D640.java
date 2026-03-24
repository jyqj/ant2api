//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.symbol.*;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound222InspectType95D640 extends GhidraScript {
  public void run() throws Exception {
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round222_type_95d640.txt"))){
      long a=0x10795d640L;
      Address addr=toAddr(a);
      SymbolTable st=currentProgram.getSymbolTable();
      out.println("ADDR="+addr);
      Symbol[] syms=st.getSymbols(addr);
      for(Symbol s: syms) out.println("SYMBOL="+s.getName(true));
      Listing l=currentProgram.getListing();
      Data d=l.getDefinedDataAt(addr);
      out.println("DATA_AT="+(d==null?"<none>":d));
      for(int i=0;i<8;i++){
        Data di=l.getDefinedDataAt(addr.add(i*8));
        out.println(String.format("+0x%x %s", i*8, di==null?"<none>":di.toString()));
      }
      Reference[] refs=getReferencesTo(addr);
      for(Reference r: refs) out.println("XREF="+r.getFromAddress());
    }
    println("Wrote /tmp/ghidra_round222_type_95d640.txt");
  }
}
