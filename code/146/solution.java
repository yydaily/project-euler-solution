import java.math.BigInteger;

class Solver {
    static final int[] REQUIRED = {1, 3, 7, 9, 13, 27};
    static final int[] GAPS = {5, 11, 15, 17, 19, 21, 23, 25};
    static final int[] PRIMES = {2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37,
                                 41, 43, 47, 53, 59, 61, 67, 71, 73, 79, 83, 89, 97};

    static boolean isPrime(long n) {
        // All inputs are odd and >= 101. The first 12 prime bases cover 64 bits.
        int s = Long.numberOfTrailingZeros(n - 1);
        BigInteger d = BigInteger.valueOf((n - 1) >> s);
        BigInteger mod = BigInteger.valueOf(n);
        BigInteger minusOne = BigInteger.valueOf(n - 1);
        for (int i = 0; i < 12; i++) {
            BigInteger x = BigInteger.valueOf(PRIMES[i]).modPow(d, mod);
            if (x.equals(BigInteger.ONE) || x.equals(minusOne))
                continue;
            for (int j = 1; j < s && !x.equals(minusOne); j++)
                x = x.multiply(x).mod(mod);
            if (!x.equals(minusOne))
                return false;
        }
        return true;
    }

    static boolean matches(long square) {
        for (int offset : REQUIRED)
            if (!isPrime(square + offset))
                return false;
        for (int offset : GAPS)
            if (isPrime(square + offset))
                return false;
        return true;
    }

    public static void main(String[] args) {
        // n = 10k. Sieve k by the forbidden residues of each required offset.
        final int size = 150_000_000 / 10;
        boolean[] blocked = new boolean[size];
        for (int p : PRIMES) {
            for (int r = 0; r < p; r++) {
                for (int offset : REQUIRED) {
                    if ((100 * r * r + offset) % p != 0)
                        continue;
                    for (int k = r; k < size; k += p)
                        blocked[k] = true;
                    break;
                }
            }
        }

        long total = 0;
        for (int k = 1; k < size; k++) {
            long n = 10L * k;
            if (!blocked[k] && matches(n * n))
                total += n;
        }
        System.out.println(total);
    }
}
