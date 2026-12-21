import java.util.Arrays;
class Solver {
    static final long MOD = 1000000007;

    static long maxAnd(int n) {
        long total = 0;
        for (int bit = 1; bit <= n; bit *= 2) {
            int count = 0;
            for (int i = 1; i <= n; ++i) {
                if ((i & bit) != 0) ++count;
            }
            total += (long)bit * (count/2) * ((count+1)/2);
        }
        return total;
    }

    static long maxXor(int n) {
        // For n <= 1000 each endpoint fits in ten bits.
        long[] edges = new long[n*(n-1)/2];
        int pos = 0;
        for (int i = 1; i <= n; ++i) {
            for (int j = 1; j < i; ++j) {
                long w = (i*i) ^ (j*j);
                edges[pos++] = (w << 20) | (i << 10) | j;
            }
        }
        Arrays.sort(edges);
        long[] best = new long[n+1];
        long answer = 0;
        for (long edge : edges) {
            long w = edge >> 20;
            int i = (int)(edge >> 10) & 1023, j = (int)edge & 1023;
            long a = best[i], b = best[j];
            best[i] = Math.max(a, b+w);
            best[j] = Math.max(b, a+w);
            answer = Math.max(answer, Math.max(a, b)+w);
        }
        return answer;
    }

    static long unreachable(int n) {
        long total = 0;
        for (int bit = 1; bit < n; bit *= 2) {
            int size = n/(2*bit)+1;
            long[] count = new long[size];
            for (int i = 0; i < n; ++i) {
                if ((i & bit) != 0) ++count[i/(2*bit)];
            }
            for (int x = 0; x < size; ++x) {
                for (int y = 0; y < size; ++y) {
                    if ((x ^ y) < size) total += count[x] * count[y] * count[x ^ y];
                }
            }
        }
        return total;
    }

    static long solve(int n) {
        long a = maxAnd(n), b = maxXor(n), c = unreachable(n);
        for (int i = 3; i <= n; ++i) {
            long next = a*b % MOD * c % MOD;
            a = b;
            b = c;
            c = next;
        }
        return c;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000));
    }
}
