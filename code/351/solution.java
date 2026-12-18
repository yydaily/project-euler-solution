import java.util.*;

class Solver {
    static Map<Integer, Long> memo = new HashMap<>();

    static long visible(int n) {
        Long cached = memo.get(n);
        if (cached != null) return cached;
        long total = 1L * n * (n + 1) / 2;
        for (int left = 2; left <= n; ) {
            int q = n / left;
            int right = n / q;
            total -= (right - left + 1) * visible(q);
            left = right + 1;
        }
        memo.put(n, total);
        return total;
    }

    static long hidden(int n) {
        return 6 * (1L * n * (n + 1) / 2 - visible(n));
    }

    public static void main(String[] args) {
        System.out.println(hidden(100000000));
    }
}
