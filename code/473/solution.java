class Solver {
    static long extend(long[] fib, long limit, int last, long value) {
        long total = value;
        // A block uses both positions k and k+3 on the positive side.
        for (int k = 2; k+5 < fib.length; k += 2) {
            if (k <= last+1) continue;
            long next = value+fib[k-1]+fib[k+5];
            if (next > limit) break;
            total += extend(fib, limit, k+3, next);
        }
        return total;
    }

    static long solve(long limit) {
        long[] fib = new long[60];
        fib[1] = 1;
        for (int i = 2; i < fib.length; i++) fib[i] = fib[i-1]+fib[i-2];
        // Count 1 separately, then branch on whether the pair at k=1 occurs.
        return 1 + extend(fib, limit, 0, 0) + (limit >= 2 ? extend(fib, limit, 1, 2) : 0);
    }

    public static void main(String[] args) {
        System.out.println(solve(10000000000L));
    }
}
