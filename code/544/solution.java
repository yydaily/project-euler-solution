class Solver {
    static final long MOD = 1000000007;
    static final int WIDTH = 9, HEIGHT = 10, DEGREE = WIDTH*HEIGHT+1;
    static java.util.List<String> states = new java.util.ArrayList<>();
    static java.util.Map<String, Integer> ids = new java.util.HashMap<>();

    // A partition is encoded by a string of component labels in first-seen order.
    static int number(char[] s) {
        int[] name = new int[256];
        int next = 'A';
        for (int i = 0; i < WIDTH; i++) {
            int x = s[i];
            if (name[x] == 0) name[x] = next++;
            s[i] = (char)name[x];
        }
        String key = new String(s);
        if (!ids.containsKey(key)) {
            ids.put(key, states.size());
            states.add(key);
        }
        return ids.get(key);
    }

    static long inverse(long a) {
        long b = 1;
        for (long e = MOD-2; e > 0; e >>= 1) {
            if ((e&1) != 0) b = b*a%MOD;
            a = a*a%MOD;
        }
        return b;
    }

    static long solve(long n) {
        states.clear();
        ids.clear();
        number("ABCDEFGHI".toCharArray());
        java.util.List<int[]> moves = new java.util.ArrayList<>();
        for (int i = 0; i < states.size(); ++i) {
            char[] s = states.get(i).toCharArray();
            int[] row = new int[2*WIDTH];
            for (int j = 0; j < WIDTH; ++j) {
                char[] t = s.clone();
                t[j] = 'Z';
                row[2*j] = number(t);
                if (j == 0) continue;
                t = s.clone();
                for (int k = 0; k < WIDTH; k++)
                    if (s[k] == s[j]) t[k] = s[j-1];
                row[2*j+1] = number(t);
            }
            moves.add(row);
        }

        int count = states.size(), stride = DEGREE+1;
        long[] dp = new long[count*stride];
        for (int q = 1; q <= DEGREE; ++q) dp[q] = 1;
        for (int r = 0; r < HEIGHT; r++) {
            for (int op = 0; op < 2*WIDTH; op++) {
                boolean vertical = op%2 == 0;
                if ((vertical && r == 0) || op == 1) continue;
                // Every destination is a fixed point. Apply its own contribution first.
                for (int i = 0; i < count; ++i) {
                    if (moves.get(i)[op] != i) continue;
                    for (int q = 1; q <= DEGREE; ++q) {
                        int pos = i*stride+q;
                        dp[pos] = vertical ? (q-1)*(dp[pos]%MOD) : 0;
                    }
                }
                for (int i = 0; i < count; ++i) {
                    int dest = moves.get(i)[op];
                    if (dest == i) continue;
                    for (int q = 1; q <= DEGREE; ++q) {
                        int pos = i*stride+q;
                        long v = dp[pos]%MOD;
                        dp[pos] = vertical ? -v : v;
                        dp[dest*stride+q] -= dp[pos];
                    }
                }
            }
        }

        // Close every component on the last frontier.
        long[] values = new long[stride];
        for (int i = 0; i < count; ++i) {
            int blocks = 0;
            for (int j = 0; j < WIDTH; j++)
                blocks = Math.max(blocks, states.get(i).charAt(j)-'A'+1);
            for (int q = 1; q <= DEGREE; ++q) {
                long v = dp[i*stride+q];
                for (int j = 0; j < blocks; ++j) v = v*q%MOD;
                values[q] = (values[q]+v+MOD)%MOD;
            }
        }
        // Lagrange interpolation of the prefix sum, including S(0)=0.
        long total = 0, prefix = 0;
        for (int i = 1; i <= DEGREE; ++i) {
            prefix = (prefix+values[i])%MOD;
            long num = 1, den = 1;
            for (int j = 0; j <= DEGREE; ++j) {
                if (i == j) continue;
                num = num*((n-j)%MOD)%MOD;
                den = den*(i-j+MOD)%MOD;
            }
            total = (total+prefix*num%MOD*inverse(den))%MOD;
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1112131415));
    }
}
