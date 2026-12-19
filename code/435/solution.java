import java.math.BigInteger;

class Solver {
    static final BigInteger MOD = BigInteger.valueOf(1307674368000L);

    static BigInteger[] fib(long n, BigInteger m) {
        if (n == 0) return new BigInteger[]{BigInteger.ZERO, BigInteger.ONE};
        BigInteger[] pair = fib(n / 2, m);
        BigInteger a = pair[0], b = pair[1];
        BigInteger c = a.multiply(b.shiftLeft(1).subtract(a)).mod(m);
        BigInteger d = a.multiply(a).add(b.multiply(b)).mod(m);
        if (n % 2 == 1) return new BigInteger[]{d, c.add(d).mod(m)};
        return new BigInteger[]{c, d};
    }

    static BigInteger polynomial(long n, int i) {
        BigInteger x = BigInteger.valueOf(i);
        BigInteger divisor = BigInteger.valueOf(i * i + i - 1);
        BigInteger m = MOD.multiply(divisor);
        BigInteger[] f = fib(n, m);
        BigInteger power = x.modPow(BigInteger.valueOf(n + 1), m);
        BigInteger numerator = power.multiply(f[0].multiply(x).add(f[1])).subtract(x);
        return numerator.mod(m).divide(divisor);
    }

    public static void main(String[] args) {
        BigInteger sum = BigInteger.ZERO;
        for (int x = 1; x <= 100; x++) sum = sum.add(polynomial(1000000000000000L, x));
        System.out.println(sum.mod(MOD));
    }
}
