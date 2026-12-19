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
        int[] mu = new int[root+1];
        boolean[] composite = new boolean[root+1];
        Arrays.fill(mu, 1);
        for (int p = 2; p <= root; ++p) {
            if (composite[p]) continue;
            for (int i = p; i <= root; i += p) {
                mu[i] = -mu[i];
                if (i > p) composite[i] = true;
            }
            for (long i = (long) p*p; i <= root; i += (long) p*p) mu[(int) i] = 0;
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
