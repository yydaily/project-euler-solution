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

    static boolean smallPrime(int p) {
        for (int d : PRIMES) {
            if (d * d > p)
                break;
            if (p % d == 0)
                return false;
        }
        return true;
    }

    public static void main(String[] args) {
        final int size = 150_000_000 / 10;
        long total = 0;
        // For n = 10k, the tests modulo 3 and 7 leave four classes k = r + 21j.
        for (int r : new int[]{1, 8, 13, 20}) {
            int length = (size - 1 - r) / 21 + 1;
            boolean[] blocked = new boolean[length];
            for (int p = 11; p < 1000; p += 2) {
                if (!smallPrime(p))
                    continue;
                boolean[] forbidden = new boolean[1000];
                for (int offset : REQUIRED)
                    forbidden[(p - offset % p) % p] = true;
                for (int j = 0; j < p; j++) {
                    int k = (r + 21 * j) % p;
                    if (forbidden[100 * k * k % p])
                        for (int i = j; i < length; i += p)
                            blocked[i] = true;
                }
            }
            if (r == 1)
                blocked[0] = false; // A required prime for n = 10 can equal p.
            for (int j = 0; j < length; j++) {
                if (blocked[j])
                    continue;
                long n = 10L * (r + 21 * j);
                if (matches(n * n))
                    total += n;
            }
        }
        System.out.println(total);
    }
}
