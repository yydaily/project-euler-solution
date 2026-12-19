class Solver {
    static java.util.Map<Long, String> memo = new java.util.HashMap<>();

    // Store ranks as character codes so lexicographic comparison is direct.
    static String first(int n, int moves) {
        if (n == 1) return String.valueOf((char)1);
        long key = ((long)n << 32) | moves;
        if (memo.containsKey(key)) return memo.get(key);
        String best = null;
        for (int r = 1; r <= n; ++r) {
            int left = moves - (r == n ? 0 : 1 << (r-1));
            if (left < 0 || left >= (1 << (n-2))) continue;
            String prev = first(n-1, left);
            StringBuilder word = new StringBuilder();
            for (int i = 0; i < n-1; ++i) {
                int x = prev.charAt(i);
                word.append((char)(x < r ? x : x+1));
            }
            word.append((char)r);
            String candidate = word.toString();
            if (best == null || candidate.compareTo(best) < 0) best = candidate;
        }
        memo.put(key, best);
        return best;
    }

    static long solve(long k) {
        while (k%2 == 0) k /= 2;
        int n = 1;
        for (long x = k; x > 0; x /= 2) ++n;
        String perm = first(n, (int)k);
        long rank = 0;
        for (int i = 0; i < n; i++) {
            rank *= n-i;
            for (int j = i+1; j < n; j++)
                if (perm.charAt(j) < perm.charAt(i)) ++rank;
        }
        return rank+1;
    }

    public static void main(String[] args) {
        long k = 1;
        for (int i = 0; i < 12; ++i) k *= 12;
        System.out.println(solve(k));
    }
}
