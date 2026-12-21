import java.math.BigInteger;
import java.math.BigDecimal;
import java.math.RoundingMode;

class Solver {
    public static void main(String[] args) {
        int n = 1000;
        BigInteger budget = BigInteger.ONE.shiftLeft(n).divide(BigInteger.TEN.pow(12));
        BigInteger ways = BigInteger.ONE, sum = BigInteger.ZERO;
        for (int j = 0; budget.signum() > 0; ++j) {
            BigInteger take = budget.min(ways);
            sum = sum.add(take.shiftLeft(j).multiply(BigInteger.valueOf(3).pow(n-j)));
            budget = budget.subtract(take);
            ways = ways.multiply(BigInteger.valueOf(n-j)).divide(BigInteger.valueOf(j+1));
        }
        BigDecimal den = new BigDecimal(BigInteger.valueOf(5).pow(n));
        System.out.println(new BigDecimal(sum).divide(den, 10, RoundingMode.HALF_UP));
    }
}
