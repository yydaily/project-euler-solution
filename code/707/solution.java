import java.math.BigInteger;

class Solver {

    static final long MOD = 1000000007;

    static int degree(BigInteger a) {

        return a.bitLength()-1;
    }

    static BigInteger remainder(BigInteger a, BigInteger b) {
        int d = degree(b);
        for (int i = degree(a); i >= d; --i)
            if (a.testBit(i)) a = a.xor(b.shiftLeft(i-d));
        return a;
    }

    static BigInteger multiply(BigInteger a, BigInteger b, BigInteger modulus) {
        BigInteger product = BigInteger.ZERO;
        for (int i = degree(b); i >= 0; --i)
            if (b.testBit(i)) product = product.xor(a.shiftLeft(i));
        return remainder(product, modulus);
    }

    static long solve(int w, int n) {
        BigInteger prev = BigInteger.ZERO, modulus = BigInteger.ONE;
        long u = 1, v = 1, ans = 0;
        for (int i = 0; i < w; ++i) {
            BigInteger next = modulus.shiftLeft(1).xor(modulus).xor(prev);
            prev = modulus;
            modulus = next;
            v = 2*v % MOD;
        }

        // Store (P_h, P_{h+1}) for heights F_0 and F_1.
        BigInteger a = BigInteger.ZERO, b = BigInteger.ONE, c = b, d = remainder(BigInteger.TWO, modulus);
        for (int i = 0; i < n; ++i) {
            BigInteger x = modulus, y = d;
            while (y.signum() != 0) {
                BigInteger r = remainder(x, y);
                x = y;
                y = r;
            }
            long ways = v;
            for (int j = degree(x); j > 0; --j) ways = ways*((MOD+1)/2) % MOD;
            ans = (ans+ways) % MOD;

            BigInteger lower = b.xor(a.shiftLeft(1));
            BigInteger p = multiply(a, d, modulus).xor(multiply(lower, c, modulus));
            BigInteger q = multiply(b, d, modulus).xor(multiply(a, c, modulus));
            a = c;
            b = d;
            c = p;
            d = q;
            long next = u*v % MOD;
            u = v;
            v = next;
        }
        return ans;
    }

    public static void main(String[] args) {
        System.out.println(solve(199, 199));
    }
}
