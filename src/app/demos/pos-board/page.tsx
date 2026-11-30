import { PosOrderBoard } from "@/components/pos/pos-order-board";

export default function DemoPosBoardPage() {
  return (
    <PosOrderBoard vendorName="Sweet Cream" demo readyHoldMinutes={2} />
  );
}
