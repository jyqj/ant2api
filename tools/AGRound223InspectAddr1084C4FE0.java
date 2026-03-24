//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.symbol.*;
import ghidra.program.model.address.Address;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound223InspectAddr1084C4FE0 extends GhidraScript {
  public void run() throws Exception {
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round223_addr_1084c4fe0.txt"))){
      long a=0x1084c4fe0L;
      Address addr=toAddr(a);
      Symbol[] syms=currentProgram.getSymbolTable().getSymbols(addr);
      out.println("ADDR="+addr);
      for(Symbol s: syms) out.println("SYMBOL="+s.getName(true));
      Listing l=currentProgram.getListing();
      for(int i=0;i<12;i++){
        Address ai=addr.add(i*8);
        Data d=l.getDefinedDataAt(ai);
        out.println(String.format("%s %s", ai, d==null?"<none>":d.toString()));
      }
      Reference[] refs=getReferencesTo(addr);
      for(Reference r: refs) out.println("XREF="+r.getFromAddress()+" type="+r.getReferenceType());
    }
    println("Wrote /tmp/ghidra_round223_addr_1084c4fe0.txt");
  }
}
