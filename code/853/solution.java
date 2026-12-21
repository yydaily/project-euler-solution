class Solver {
    static long fib(int n) {
        long a = 0, b = 1;
        for (int i = 0; i < n; ++i) {
            long next = a+b;
            a = b;
            b = next;
        }
        return a;
    }

    // The only maximal proper divisors of 120 are 60, 40 and 24.
    static long contribution(long d) {
        if (d >= 1000000000 || fib(30)%d == 0 || fib(20)%d == 0 || fib(12)%d == 0)
            return 0;
        return d;
    }

    static long solve() {
        long target = fib(60), total = 0;
        for (long d = 1; d*d <= target; ++d) {
            if (target%d != 0) continue;
            total += contribution(d);
            if (d*d != target) total += contribution(target/d);
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
