class Solver {
    static final java.util.Map<Long, Long> memo = new java.util.HashMap<>();

    static long solve(long n) {
        if (memo.containsKey(n)) return memo.get(n);
        long odds = (n+1)/2, total = odds*odds;
        // Remove odd multipliers greater than one, grouped by floor(n/d).
        for (long d = 3; d <= n; ) {
            long q = n/d, last = n/q;
            long count = (last-d)/2+1;
            total -= count*solve(q);
            d += 2*count;
        }
        memo.put(n,total);
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(500000000));
    }
}
