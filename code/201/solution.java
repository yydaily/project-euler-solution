import java.math.BigInteger;
import java.util.Arrays;

class Solver {
    public static void main(String[] args) {
        // Bit s records whether sum s occurs at least once or at least twice.
        BigInteger[] seen = new BigInteger[51];
        BigInteger[] repeated = new BigInteger[51];
        Arrays.fill(seen, BigInteger.ZERO);
        Arrays.fill(repeated, BigInteger.ZERO);
        seen[0] = BigInteger.ONE;
        long total = 0;
        for (int i = 1; i <= 100; i++) {
            int square = i * i;
            total += square;
            for (int k = Math.min(i, 50); k >= Math.max(1, i - 50); k--) {
                BigInteger added = seen[k - 1].shiftLeft(square);
                repeated[k] = repeated[k].or(repeated[k - 1].shiftLeft(square))
                                         .or(seen[k].and(added));
                seen[k] = seen[k].or(added);
            }
        }

        // Complementary 50-element subsets pair unique sums to total.
        BigInteger unique = seen[50].xor(repeated[50]);
        System.out.println(unique.bitCount() * total / 2);
    }
}
