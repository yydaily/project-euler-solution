import java.util.HashMap;
class Solver {
    static final long BASE = 1L << 46;
    static final long UNIT = 2048;

    static long solve(int n) {
        long[] table = new long[n+1];
        HashMap<Long,Long> freq = new HashMap<>(), pairs = new HashMap<>();
        for (int i = 1; i <= n; ++i) {
            int q = i/3, r = i%3;
            long key = table[q], f = key/BASE;
            if (r == 1) key += UNIT*BASE;
            else if (r == 2) key ^= 1;
            else if (f > 0) key -= (f >= 2*UNIT ? UNIT : f/2)*BASE;
            else {
                key &= 1;
                int bit = 1;
                for (; q > 0; q /= 3) {
                    if (q%3 == 2) key += 1L << bit;
                    else bit += 5;
                }
            }
            table[i] = key;
            freq.merge(key, 1L, Long::sum);
        }

        long[] keys = freq.keySet().stream().mapToLong(Long::longValue).toArray();
        long[] counts = new long[keys.length];
        for (int i = 0; i < keys.length; ++i) {
            long a = keys[i], x = freq.get(a);
            counts[i] = x;
            pairs.merge(2*(a & ~1L), x*(x+1)/2, Long::sum);
            for (int j = 0; j < i; ++j) {
                long b = keys[j];
                pairs.merge(a+b-2*(a & b & 1), x*counts[j], Long::sum);
            }
        }
        long answer = 0;
        for (long count : pairs.values()) answer += count*count;
        return answer;
    }

    public static void main(String[] args) {
        System.out.println(solve(100000));
    }
}
