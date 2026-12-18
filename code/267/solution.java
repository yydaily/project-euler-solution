import java.math.BigInteger;
import java.util.Locale;

class Solver {
    public static void main(String[] args) {
        BigInteger target = BigInteger.valueOf(2000).pow(1000).multiply(BigInteger.TEN.pow(9));
        int low = 333, high = 1000;
        while (high - low > 1) {
            int w = (low + high) / 2;
            int losses = 1000 - w;
            BigInteger value = BigInteger.valueOf(6L * w).pow(w)
                    .multiply(BigInteger.valueOf(3L * losses).pow(losses));
            if (value.compareTo(target) >= 0) high = w;
            else low = w;
        }
        BigInteger favorable = BigInteger.ZERO, choose = BigInteger.ONE;
        for (int w = 1000; w >= high; --w) {
            favorable = favorable.add(choose);
            choose = choose.multiply(BigInteger.valueOf(w)).divide(BigInteger.valueOf(1001 - w));
        }
        BigInteger scaled = favorable.multiply(BigInteger.TEN.pow(12))
                .add(BigInteger.ONE.shiftLeft(999)).shiftRight(1000);
        System.out.printf(Locale.ROOT, "0.%012d%n", scaled);
    }
}
