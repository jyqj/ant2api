//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound220DumpHandleB8Lead extends GhidraScript {
  public void run() throws Exception {
    Listing l=currentProgram.getListing();
    long start=0x1018983c0L, end=0x101898460L;
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round220_handle_b8_lead.txt"))){
      Instruction inst=l.getInstructionAt(toAddr(start));
      while(inst!=null && inst.getAddress().getOffset()<=end){
        out.println(inst.getAddress()+"\t"+inst.toString());
        inst=inst.getNext();
      }
    }
    println("Wrote /tmp/ghidra_round220_handle_b8_lead.txt");
  }
}
