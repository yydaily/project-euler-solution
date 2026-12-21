class Solver {
    static long solve() {
        long n = 1;
        for (int i = 0; i < 10; ++i) n *= 7;
        long total = n * (n-1) / 2;
        for (int d = 1; d <= 7; ++d) {
            for (int k = 0; ; ++k) {
                long capacity = 1L << k;
                if (k > d) capacity -= (1L << (k-d)) - 1 - (k-d);
                if (capacity >= n) break;
                total += n - capacity;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
