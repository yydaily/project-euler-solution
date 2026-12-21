class Solver {
    static int[] primes;
    static int size;

    static long visit(long n, int start, long a, long b, long c) {
        long total = n*a;
        for (int i = start; i < size; ++i) {
            int p = primes[i];
            if (p > n) break;
            if (p%3 == 1) total += visit(n/p, i+1, c-a, a-b, b-c);
            else total += visit(n/p, i+1, b-a, c-b, a-c);
        }
        return total;
    }

    static long solve(long n, int bound) {
        primes = new int[bound];
        size = 0;
        for (int p = 2; p <= bound; ++p) {
            boolean prime = p != 3;
            for (int j = 2; j*j <= p; ++j)
                if (p%j == 0) prime = false;
            if (prime) primes[size++] = p;
        }
        return visit(n, 0, 1, 0, 0);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L, 120));
    }
}
