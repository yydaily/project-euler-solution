import java.util.*;
class Solver {
    static final long MOD = 409120391;

    static List<Long> divisors(long n) {
        List<Long> out = new ArrayList<>();
        out.add(1L);
        while (n % 2 == 0) n /= 2;
        for (long p = 3; n > 1; p += 2) {
            if (p*p > n) p = n;
            int size = out.size();
            long power = 1;
            while (n % p == 0) {
                n /= p;
                power *= p;
                for (int i = 0; i < size; ++i) out.add(out.get(i)*power);
            }
        }
        return out;
    }

    static void partitions(long n, long bound, List<Long> div, List<Long> path,
                           List<List<Long>> out) {
        if (n == 1) {
            out.add(new ArrayList<>(path));
            return;
        }
        for (long d : div) {
            if (d <= 1 || d > bound || n % d != 0) continue;
            path.add(d/2);
            partitions(n/d, d, div, path, out);
            path.remove(path.size()-1);
        }
    }

    static long minimum(long target) {
        List<Integer> one = new ArrayList<>(), three = new ArrayList<>();
        for (int p = 3; p < 500; p += 2) {
            boolean prime = true;
            for (int d = 3; d*d <= p; d += 2)
                if (p % d == 0) prime = false;
            if (prime) (p % 4 == 1 ? one : three).add(p);
        }
        long[] best = null;
        long s = target+1;
        List<Long> div = divisors(s);
        for (long a : div) {
            long b = 2*(s/a)-1;
            List<List<Long>> left = new ArrayList<>(), right = new ArrayList<>();
            partitions(a, a, div, new ArrayList<>(), left);
            partitions(b, b, divisors(b), new ArrayList<>(), right);
            for (List<Long> l : left) for (List<Long> r : right) {
                for (int even = 0; even <= 1 && even <= r.size(); ++even) {
                    long[] e = new long[500];
                    if (even == 1) e[2] = r.get(0)+1;
                    for (int i = 0; i < l.size(); ++i) e[one.get(i)] = l.get(i);
                    for (int i = even; i < r.size(); ++i) e[three.get(i-even)] = r.get(i);
                    double delta = 0;
                    if (best != null) {
                        for (int p = 2; p < 500; ++p)
                            if (e[p] != best[p]) delta += (e[p]-best[p])*Math.log(p);
                    }
                    if (best == null || delta < 0) best = e;
                }
            }
        }
        long value = 1;
        for (int p = 2; p < 500; ++p) {
            long base = p;
            for (long e = best[p]; e > 0; e /= 2) {
                if (e % 2 == 1) value = value*base % MOD;
                base = base*base % MOD;
            }
        }
        return value;
    }

    static long solve() {
        long total = 0, target = 1;
        for (int k = 1; k <= 18; ++k) {
            target *= 10;
            total += minimum(target);
        }
        return total % MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
