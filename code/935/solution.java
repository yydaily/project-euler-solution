import java.util.*;
class Solver {
    static final Map<Integer, Long> cache = new HashMap<>();

    static long oddMertens(int n) {
        if (n == 0) return 0;
        if (cache.containsKey(n)) return cache.get(n);
        long total = 1;
        for (int i = 3; i <= n; ) {
            int q = n/i, end = n/q;
            total -= ((end+1)/2 - i/2) * oddMertens(q);
            i = end+1;
        }
        cache.put(n, total);
        return total;
    }

    static long count(int limit, int kind) {
        long total = 0;
        for (int i = 1; i <= limit; ) {
            int q = limit/i, end = limit/q;
            long t = kind == 1 ? q : (kind == 2 ? (q+1)/2 : (q-1)/2);
            total += (oddMertens(end)-oddMertens(i-1)) * (t*t/4);
            i = end+1;
        }
        return total;
    }

    static long solve(int n) {
        return count(n/4+1, 1) + count(n/2+1, 2) + count(n+1, 4);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
