//@category Analysis
import ghidra.app.script.GhidraScript;
import ghidra.program.model.listing.*;
import java.io.*;
public class AGRound221DumpHandleB8LeadMore extends GhidraScript {
  public void run() throws Exception {
    Listing l=currentProgram.getListing();
    long start=0x101898340L, end=0x1018983d8L;
    try(PrintWriter out=new PrintWriter(new FileWriter("/tmp/ghidra_round221_handle_b8_lead_more.txt"))){
      Instruction inst=l.getInstructionAt(toAddr(start));
      while(inst!=null && inst.getAddress().getOffset()<=end){
        out.println(inst.getAddress()+"\t"+inst.toString());
        inst=inst.getNext();
      }
    }
    println("Wrote /tmp/ghidra_round221_handle_b8_lead_more.txt");
  }
}
