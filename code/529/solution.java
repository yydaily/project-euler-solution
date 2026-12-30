class Solver {
    static final long MOD = 1000000007;

    static long[] sequence() {
        // Encode (suffix mask, uncovered sum) as 10*mask+gap.
        final int capacity = 10240;
        int[] id = new int[capacity], state = new int[capacity], edges = new int[10*capacity];
        java.util.Arrays.fill(id, -1);
        int size = 1;
        state[0] = 10;
        id[10] = 0;
        for (int i = 0; i < size; ++i) {
            int mask = state[i]/10, gap = state[i]%10;
            for (int d = 0; d < 10 && gap+d <= 10; ++d) {
                int moved = mask << d;
                int key = 10*((moved&1023)|1) + ((moved&1024) != 0 ? 0 : gap+d);
                if (id[key] < 0) {
                    id[key] = size;
                    state[size++] = key;
                }
                edges[10*i+d] = id[key];
            }
        }

        long[] dp = new long[size], values = new long[2*size];
        dp[0] = 1;
        for (int t = 0; t < 2*size; ++t) {
            long[] next = new long[size];
            for (int i = 0; i < size; ++i) {
                long v = dp[i]%MOD;
                int gap = state[i]%10;
                if (gap == 0) values[t] += v;
                for (int d = 0; d < 10 && gap+d <= 10; ++d)
                    next[edges[10*i+d]] += v;
            }
            values[t] %= MOD;
            dp = next;
        }
        return values;
    }

    static long inverse(long a) {
        long result = 1;
        for (long e = MOD-2; e > 0; e >>= 1) {
            if ((e&1) != 0) result = result*a%MOD;
            a = a*a%MOD;
        }
        return result;
    }

    // Berlekamp-Massey. c[0] stays equal to one.
    static long[] recurrence(long[] v) {
        int n = v.length;
        long[] c = new long[n+1], old = new long[1];
        c[0] = old[0] = 1;
        int degree = 0, oldDegree = 0, shift = 1;
        long last = 1;
        for (int i = 0; i < n; ++i) {
            long delta = v[i];
            for (int j = 1; j <= degree; ++j) delta = (delta+c[j]*v[i-j])%MOD;
            if (delta != 0) {
                long factor = delta*inverse(last)%MOD;
                long[] saved = 2*degree <= i ? java.util.Arrays.copyOf(c, degree+1) : null;
                for (int j = shift; j <= shift+oldDegree && j <= n; ++j)
                    c[j] = (c[j]+MOD-factor*old[j-shift]%MOD)%MOD;
                if (2*degree <= i) {
                    oldDegree = degree;
                    degree = i+1-degree;
                    old = saved;
                    last = delta;
                    shift = 0;
                }
            }
            ++shift;
        }
        long[] coeff = new long[degree];
        for (int i = 0; i < degree; i++) coeff[i] = (MOD-c[i+1])%MOD;
        return coeff;
    }

    static long solve(long n) {
        long[] v = sequence(), coeff = recurrence(v);
        int k = coeff.length;
        long[] a = new long[2*k];
        a[0] = 1;
        long bit = 1;
        while (bit <= n/2) bit *= 2;
        // Square and optionally multiply by x, then reduce high powers.
        for (; bit > 0; bit >>= 1) {
            long[] b = new long[2*k];
            int shift = (n&bit) != 0 ? 1 : 0;
            for (int i = 0; i < k; i++) {
                if (a[i] == 0) continue;
                // Each off-diagonal product appears twice in a square.
                int diag = 2*i+shift;
                b[diag] = (b[diag]+a[i]*a[i])%MOD;
                for (int j = i+1; j < k; j++) {
                    int pos = i+j+shift;
                    b[pos] = (b[pos]+2*a[i]*a[j])%MOD;
                }
            }
            for (int i = 2*k-1; i >= k; --i) {
                if (b[i] == 0) continue;
                for (int j = 0; j < k; j++)
                    b[i-1-j] = (b[i-1-j]+b[i]*coeff[j])%MOD;
            }
            a = b;
        }
        long total = MOD-1; // exclude zero
        for (int i = 0; i < k; ++i) total = (total+a[i]*v[i])%MOD;
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000000000000000L));
    }
}
