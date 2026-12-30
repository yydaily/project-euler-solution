class Solver {
    public static void main(String[] args) {
        final int limit = 10_000_000;
        short[] divisors = new short[limit + 1];
        int[] primes = new int[(int) Math.sqrt(limit)];
        int size = 0, total = 0;
        divisors[1] = 1;
        for (int n = 2; n <= limit; ++n) {
            if (divisors[n] == 0) {
                if (n <= limit / n) primes[size++] = n;
                divisors[n] = 2;
            }
            if (divisors[n] == divisors[n - 1]) ++total;
            for (int i = 0; i < size; ++i) {
                int p = primes[i];
                if (p > limit / n) break;
                int product = n * p;
                if (n % p == 0) {
                    // The counts at n/p, n, n*p form an arithmetic progression.
                    divisors[product] = (short) (2 * divisors[n] - divisors[n / p]);
                    break;
                }
                divisors[product] = (short) (divisors[n] * 2);
            }
        }
        System.out.println(total);
    }
}
