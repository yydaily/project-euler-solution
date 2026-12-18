class Solver {
    static final long MOD = 40353607;  // 7^9

    static long geometric(long base, long count) {
        long total = 0, block = 1, factor = base;
        while (count > 0) {
            if (count % 2 == 1) total = (total * factor + block) % MOD;
            block = block * (factor + 1) % MOD;
            factor = factor * factor % MOD;
            count /= 2;
        }
        return total;
    }

    static long solve(long last) {
        long count = last + 1;
        return (geometric(4, count) - geometric(3, count) + 2 * geometric(2, count) + MOD) % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
