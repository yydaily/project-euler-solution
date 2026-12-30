import java.util.Arrays;

class Solver {
    static long orderedTriples(long x) {
        long total = 0;
        for (long a = 1; a*a*a <= x; ++a) {
            long y = x / a, m = (long) Math.sqrt(y);
            // Sort a <= b <= c. Correct multiplicities for a=b and b=c.
            long count = 0;
            for (long b = a; b <= m; ++b) count += y/b - b + 1;
            total += 6*count - 3*(y/a-a+1) - 3*(m-a+1) + 1;
        }
        return total;
    }

    static long solve(long n) {
        int root = (int) Math.sqrt(n);
        // Sentinel 2 means not visited. Only primes up to sqrt(root) are needed.
        byte[] mu = new byte[root + 1];
        Arrays.fill(mu, (byte) 2);
        int[] primes = new int[(int) Math.sqrt(root)];
        int size = 0;
        if (root > 0) mu[1] = 1;
        for (int i = 2; i <= root; ++i) {
            if (mu[i] == 2) {
                mu[i] = -1;
                if (i <= root / i) primes[size++] = i;
            }
            for (int j = 0; j < size; ++j) {
                int p = primes[j];
                if (p > root / i) break;
                if (i % p == 0) {
                    mu[i * p] = 0;
                    break;
                }
                mu[i * p] = (byte) -mu[i];
            }
        }
        long total = 0;
        for (int d = 1; d <= root; ++d)
            if (mu[d] != 0) total += mu[d] * orderedTriples(n / ((long) d*d));
        return (total + n) / 2;  // Each diagonal pair was counted just once.
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
