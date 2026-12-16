import java.math.BigInteger;

class Solver {
    public static void main(String[] args) {
        BigInteger p = BigInteger.ONE, q = BigInteger.ONE;
        BigInteger threshold = BigInteger.TEN;
        int count = 0;
        for (int i = 0; i < 1000; i++) {
            // 1 + 1/(1 + p/q) = (p + 2q)/(p + q). This preserves coprimality.
            BigInteger nextQ = p.add(q);
            p = nextQ.add(q);
            q = nextQ;

            // Keep the smallest power of ten strictly above the denominator.
            while (q.compareTo(threshold) >= 0) {
                threshold = threshold.multiply(BigInteger.TEN);
            }
            if (p.compareTo(threshold) >= 0) {
                count++;
            }
        }
        System.out.println(count);
    }
}
