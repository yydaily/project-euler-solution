class Solver {
    static long countForms(long bound, int[] primes, int[] prefix) {
        long total = 0;
        int size = primes.length;
        // Split-prime exponents (2, 2, 1), with the squared primes ordered.
        for (int i = 0; i < size; ++i) {
            long p = primes[i];
            if (p * p * p * p > bound) break;
            for (int j = i + 1; j < size; ++j) {
                long q = primes[j];
                long rest = bound / (p * p) / (q * q);
                if (rest < 7) break;
                for (int t : primes) {
                    if (t > rest) break;
                    if (t != p && t != q) total += prefix[(int) (rest / t)];
                }
            }
        }

        // The remaining feasible exponent pairs are (12, 1) and (7, 2).
        for (int e = 1; e <= 2; ++e) {
            int a = e == 1 ? 12 : 7;
            for (int p : primes) {
                long rest = bound;
                for (int i = 0; i < a; ++i) rest /= p;
                if (rest == 0) break;
                for (int q : primes) {
                    long m = e == 1 ? q : 1L * q * q;
                    if (m > rest) break;
                    if (q != p) total += prefix[(int) (rest / m)];
                }
            }
        }
        return total;
    }

    static long solve() {
        final long limit = 500000000000L;
        final long bound = (long) (limit / Math.sqrt(3.0));
        int top = (int) (bound / (7 * 7 * 13 * 13));
        boolean[] composite = new boolean[top + 1];
        for (int p = 2; p <= top / p; ++p) {
            if (composite[p]) continue;
            for (int j = p * p; j <= top; j += p) composite[j] = true;
        }
        int count = 0;
        for (int p = 7; p <= top; p += 3) {
            if (!composite[p]) ++count;
        }
        int[] primes = new int[count];
        count = 0;
        for (int p = 7; p <= top; p += 3) {
            if (!composite[p]) primes[count++] = p;
        }
        int cap = top / 19;
        int[] prefix = new int[cap + 1];
        for (int p : primes) {
            if (p > cap) break;
            for (int j = p; j <= cap; j += p) prefix[j] = 1;
        }
        for (int i = 1; i <= cap; ++i) prefix[i] = prefix[i - 1] + 1 - prefix[i];
        return countForms(bound, primes, prefix) + countForms(limit / 3, primes, prefix);
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
