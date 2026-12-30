import java.math.BigInteger;
import java.math.BigDecimal;
import java.math.RoundingMode;

class Solver {
    public static void main(String[] args) {
        int n = 1000;
        BigInteger budget = BigInteger.ONE.shiftLeft(n).divide(BigInteger.TEN.pow(12));
        BigInteger ways = BigInteger.ONE, sum = BigInteger.ZERO;
        BigInteger three = BigInteger.valueOf(3);
        for (int j = 0; budget.signum() > 0; ++j) {
            // Both budget and ways include the factor 2^j.
            sum = sum.multiply(three);
            if (ways.compareTo(budget) >= 0) {
                sum = sum.add(budget).multiply(three.pow(n-j));
                break;
            }
            sum = sum.add(ways);
            budget = budget.subtract(ways).shiftLeft(1);
            ways = ways.multiply(BigInteger.valueOf(2*(n-j))).divide(BigInteger.valueOf(j+1));
        }
        BigDecimal den = new BigDecimal(BigInteger.valueOf(5).pow(n));
        System.out.println(new BigDecimal(sum).divide(den, 10, RoundingMode.HALF_UP));
    }
}
