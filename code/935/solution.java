import java.util.*;
class Solver {
    static final Map<Integer, Long> cache = new HashMap<>();

    static int[] small = new int[1];

    static void prepare(int n) {
        int split = 1;
        while (1L*split*split*split < n) ++split;
        int size = (n/split+1)/2;
        // Entry i represents the odd number 2*i-1.
        small = new int[size+1];
        if (size > 0) small[1] = 1;
        for (int i = 1; i <= size; ++i) {
            int mu = small[i], step = 2*i-1;
            if (mu != 0)
                for (int j = i+step; j <= size; j += step) small[j] -= mu;
            small[i] += small[i-1];
        }
    }

    static long oddMertens(int n) {
        if ((n+1)/2 < small.length) return small[(n+1)/2];
        Long cached = cache.get(n);
        if (cached != null) return cached;
        long total = 1;
        for (int i = 3; i <= n; ) {
            int q = n/i, count = (n/q-i)/2+1;
            total -= count * oddMertens(q);
            i += 2*count;
        }
        cache.put(n,total);
        return total;
    }

    static long count(int limit, int kind) {
        long total = 0, prev = 0;
        for (int i = 1; i <= limit; ) {
            int q = limit/i;
            long t = kind == 1 ? q : (kind == 2 ? (q+1)/2 : (q-1)/2);
            if (t < 2) break;
            int end = limit/q;
            long curr = oddMertens(end);
            total += (curr-prev) * (t*t/4);
            prev = curr;
            i = (end+1) | 1;
        }
        return total;
    }

    static long solve(int n) {
        prepare(n+1);
        return count(n/4+1, 1) + count(n/2+1, 2) + count(n+1, 4);
    }

    public static void main(String[] args) {
        System.out.println(solve(100000000));
    }
}
