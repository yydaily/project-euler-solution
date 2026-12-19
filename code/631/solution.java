class Solver {
    static final int MOD = 1000000007;
    static int inf;
    static long length;
    static java.util.Map<Long,Long> memo = new java.util.HashMap<>();

    static long count(long left, int budget, int a, int b, int need) {
        if (left < need) return 0;
        if (b == 0) return (left-need+1)%MOD;
        // At most budget+2 more steps before the tail becomes increasing.
        long key = ((((length-left)*64+budget)*64+a)*64+b)*64+need;
        if (memo.containsKey(key)) return memo.get(key);
        long total = need == 0 ? 1 : 0;
        for (int i = 0; i <= budget && i <= b && i < left; ++i) {
            int upper = i >= a ? i : (b == inf ? inf : b-1);
            total += count(left-1, budget-i, i < a ? i : a, upper, i > need-1 ? i : need-1);
        }
        total %= MOD;
        memo.put(key, total);
        return total;
    }

    static long solve(long n, int m) {
        length = n;
        inf = m+1;
        memo.clear();
        return count(n, m, inf, inf, 0);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L, 40));
    }
}
