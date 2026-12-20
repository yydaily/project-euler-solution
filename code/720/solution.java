class Solver {
    static final long MOD = 1000000007;

    // Emit all but the two endpoints. A local value x adds a*x+b to its digit.
    static long interior(int n, long a, long b, int left, long rank) {
        if (n == 4) {
            rank = (rank * left + 1 + 2 * a + b) % MOD;
            return (rank * (left - 1) + a + b) % MOD;
        }
        int m = n / 2;
        rank = interior(m, 2 * a + 1, b, left, rank);
        left -= m - 2;
        rank = (rank * left + a + b) % MOD;
        rank = (rank * (left - 1) + m - 2 + a * (n - 2) + b) % MOD;
        return interior(m, 2 * a, a + b, left - 2, rank);
    }

    static long solve(int n) {
        return (interior(n, 0, 0, n - 1, 0) + 1) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1 << 25));
    }
}
