import java.math.BigInteger;

class Solver {
    static long solve(int n, int m) {
        int limit = Math.min(n-m, (60*n + m-1)/m);
        int[] phi = new int[limit+1];
        for (int i = 1; i <= limit; ++i) phi[i] = i;
        for (int p = 2; p <= limit; ++p)
            if (phi[p] == p)
                for (int j = p; j <= limit; j += p) phi[j] -= phi[j]/p;

        BigInteger unit = BigInteger.TEN.pow(18);
        BigInteger weight = BigInteger.TEN.pow(24);
        BigInteger total = BigInteger.ZERO;
        for (int k = 1; k <= limit; ++k) {
            weight = weight.multiply(BigInteger.valueOf(n-m-k+1))
                           .divide(BigInteger.valueOf(n-k+1));
            total = total.add(weight.multiply(BigInteger.valueOf(phi[k])));
        }
        return total.add(unit.shiftRight(1)).divide(unit).longValueExact();
    }

    public static void main(String[] args) {
        long v = solve(12345678, 12345);
        System.out.printf("%d.%06d%n", v/1000000, v%1000000);
    }
}
