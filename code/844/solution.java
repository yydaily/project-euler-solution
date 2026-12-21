import java.math.BigInteger;
import java.util.*;
class Solver {
    static final long MOD = 1405695061;
    static final long LIMIT = 1000000000000000000L;

    static void visit(int k, List<Long> row, BigInteger sum, Set<Long> seen) {
        seen.add(row.get(row.size()-1));
        for (int i = row.size() < k ? -1 : 0; i < row.size()-1; ++i) {
            BigInteger x = i < 0 ? BigInteger.ONE : BigInteger.valueOf(row.get(i));
            BigInteger rest = sum.subtract(x.multiply(x));
            BigInteger y = rest.divide(x);
            if (y.compareTo(BigInteger.valueOf(LIMIT)) > 0) continue;
            List<Long> child = new ArrayList<>(row);
            if (i >= 0) child.remove(i);
            child.add(y.longValue());
            visit(k, child, rest.add(y.multiply(y)), seen);
        }
    }

    static long cutoff(long top, int depth) {
        long lo = 2, hi = top+1;
        while (hi-lo > 1) {
            long k = (lo+hi)/2, a = 1, b = k-1;
            for (int r = 1; r < depth; ++r) {
                if (b > (LIMIT+a)/k) {
                    b = LIMIT+1;
                    break;
                }
                long next = k*b-a;
                a = b;
                b = next;
            }
            if (b <= LIMIT) lo = k;
            else hi = k;
        }
        return lo;
    }

    static long prefix(long k, int depth) {
        k %= MOD;
        long s = k*(k+1)/2%MOD;
        if (depth == 1) return s;
        if (depth == 2) return (k*(k+1)%MOD*(2*k+1)%MOD*1171412551-k)%MOD;
        return (s*s-2*s)%MOD;
    }

    static long solve() {
        long[] bounds = {LIMIT, LIMIT, 0, 0, 0};
        for (int d = 2; d <= 3; ++d) bounds[d] = cutoff(bounds[d-1], d);
        long root = 1;
        while ((root+1)*(root+1)*(root+1)*(root+1) <= LIMIT) ++root;
        bounds[4] = root+2;
        long total = 0;
        for (int k = 3; k <= bounds[4]; ++k) {
            Set<Long> seen = new HashSet<>();
            seen.add(1L);
            visit(k, Collections.singletonList(k-1L), BigInteger.valueOf((long)k*(k-1)), seen);
            for (long x : seen) total = (total+x)%MOD;
        }
        for (int d = 1; d <= 3; ++d)
            total = (total+prefix(bounds[d],d)-prefix(bounds[d+1],d))%MOD;
        return (total+MOD)%MOD;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
