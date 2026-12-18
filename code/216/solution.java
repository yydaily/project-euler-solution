import java.util.BitSet;

class Solver {
    static long power(long a, int e, int p) {
        long result = 1;
        while (e > 0) {
            if ((e & 1) != 0) result = result * a % p;
            a = a * a % p;
            e >>= 1;
        }
        return result;
    }

    // Find r with 2*r*r = 1 (mod p).
    static int root(int p) {
        if (p % 8 == 7) return (int) power(2, (p - 3) / 4, p);
        // Tonelli-Shanks variant maintaining t = 2*r*r (mod p).
        int q = p - 1, s = 0;
        while (q % 2 == 0) {
            q /= 2;
            s++;
        }
        int z = 3;
        while (power(z, (p - 1) / 2, p) == 1) z++;
        long c = power(z, q, p);
        long r = power(2, (q - 1) / 2, p);
        long t = 2 * r * r % p;
        while (t != 1) {
            int i = 0;
            for (long u = t; u != 1; u = u * u % p) i++;
            long b = power(c, 1 << (s - i - 1), p);
            r = r * b % p;
            c = b * b % p;
            t = t * c % p;
            s = i;
        }
        return (int) r;
    }

    public static void main(String[] args) {
        final int limit = 50_000_000;
        int bound = (int) Math.sqrt(2L * limit * limit - 1);
        BitSet sieve = new BitSet(bound + 1);
        for (int p = 3; p * p <= bound; p += 2) {
            if (sieve.get(p)) continue;
            for (int j = p * p; j <= bound; j += 2 * p) sieve.set(j);
        }
        BitSet composite = new BitSet(limit + 1);
        for (int p = 7; p <= bound; p += 2) {
            if (sieve.get(p) || (p % 8 != 1 && p % 8 != 7)) continue;
            int r = root(p);
            for (int start : new int[]{r, p - r}) {
                if (2L * start * start - 1 == p) start += p;  // Keep the prime itself.
                for (int n = start; n <= limit; n += p) composite.set(n);
            }
        }
        System.out.println(limit - 1 - composite.cardinality());
    }
}
