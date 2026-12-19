class Solver {
    static final int N = 90;
    static long[] mod = new long[N+1];
    static long[] memo = new long[118098];

    static int prefix(long x, long[] path) {
        int len = 0;
        while ((x & (x-1)) != 0) {
            if (len == N) return 0;
            path[len++] = x;
            x = x%2 == 0 ? x/2 : 3*x+1;
        }
        return len;
    }

    static boolean reversedPair(long[] path, int len) {
        long num = 1, den = 1;
        for (int i = 1; i < len; i++) {
            if (path[i-1]%2 == 1) num *= 3;
            else if (den < (1L<<60)) den *= 2;
            // 35 odd steps leave at most 54 even steps, hence no reversal.
            if (num > (1L<<54)) return false;
            if (num < den && path[i] > path[0]) return true;
        }
        return false;
    }

    static long ancestors(long x, int steps) {
        if (steps == 0 || x%3 == 0) return 1;
        // Cache at one depth, where the residue table is small.
        if (steps == 20 && memo[(int)x] != 0) return memo[(int)x];
        long m = mod[steps-1];
        long total = ancestors(2*x%m, steps-1);
        if (x%6 == 4) total += ancestors((x-1)/3%m, steps-1);
        if (steps == 20) memo[(int)x] = total;
        return total;
    }

    static long solve() {
        long a = 0, b = 1;
        for (int i = 0; i < N; i++) {
            long next = a+b;
            a = b;
            b = next;
        }
        mod[0] = 2;
        for (int i = 1; i <= 75; i++) mod[i] = mod[i-1]*(i%2 == 1 ? 3 : 1);

        // Every reversal must visit a value below 400.
        long[] path = new long[N];
        int bound = 0;
        for (int i = 3; i < 400; i++) {
            int len = prefix(i,path);
            for (int j = 0; j < len; j++)
                if (path[j] > bound) bound = (int)path[j];
        }
        boolean[] bad = new boolean[bound+1];
        for (int i = 3; i <= bound; i++) {
            int len = prefix(i,path);
            bad[i] = reversedPair(path,len);
        }
        for (int i = 3; i <= bound; i++) {
            if (!bad[i]) continue;
            int len = prefix(i,path);
            boolean last = true;
            for (int j = 1; j < len; j++)
                if (path[j] <= bound && bad[(int)path[j]]) last = false;
            if (last) a += ancestors(i,N-len);
        }
        return a;
    }

    public static void main(String[] args) {
        System.out.println(solve());
    }
}
