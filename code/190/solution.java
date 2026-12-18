import java.math.BigInteger;

class Solver {
    public static void main(String[] args) {
        BigInteger numerator = BigInteger.ONE;
        long total = 0;
        for (int m = 1; m <= 15; ++m) {
            // At the maximum x_i = 2*i/(m+1). Reuse the numerator for the next m.
            numerator = numerator.multiply(BigInteger.valueOf(2 * m).pow(m));
            if (m == 1) continue;
            int power = m * (m + 1) / 2;
            BigInteger denominator = BigInteger.valueOf(m + 1).pow(power);
            total += numerator.divide(denominator).longValueExact();
        }
        System.out.println(total);
    }
}
