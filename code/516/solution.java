class Solver {
    static java.util.ArrayList<Long> smooth = new java.util.ArrayList<>();
    static java.util.ArrayList<Long> primes = new java.util.ArrayList<>();
    static long[] prefix;

    static boolean prime(long n) {
        if (n%2 == 0) return false;
        for (long d = 3; d*d <= n; d += 2)
            if (n%d == 0) return false;
        return true;
    }

    static long visit(long base, int start, long limit) {
        long bound = limit/base;
        int lo = 0, hi = smooth.size();
        while (lo < hi) {
            int mid = (lo+hi)/2;
            if (smooth.get(mid) <= bound) lo = mid+1;
            else hi = mid;
        }
        long total = base * prefix[lo];
        for (int i = start; i < primes.size(); ++i) {
            long p = primes.get(i);
            if (p > bound) break;
            total += visit(base*p, i+1, limit);
        }
        return total & 0xffffffffL;
    }

    static long solve(long limit) {
        smooth.clear();
        primes.clear();
        smooth.add(1L);
        for (int p : new int[]{2, 3, 5}) {
            for (int i = 0; i < smooth.size(); ++i) {
                long next = p * smooth.get(i);
                if (next <= limit) smooth.add(next);
            }
        }
        java.util.Collections.sort(smooth);
        prefix = new long[smooth.size()+1];
        int i = 0;
        for (long h : smooth) {
            prefix[i+1] = prefix[i]+h;
            ++i;
            if (h >= 5 && h < limit && prime(h+1)) primes.add(h+1);
        }
        return visit(1, 0, limit);
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000L));
    }
}
