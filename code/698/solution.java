class Solver {
    static final int MOD = 123123123;

    static boolean valid(int n) {
        if (n == 1) return true;
        int[] freq = new int[3];
        for (; n > 0; n /= 10) {
            int d = n%10;
            if (d < 1 || d > 3) return false;
            ++freq[d-1];
        }
        for (int f : freq)
            if (f > 0 && !valid(f)) return false;
        return true;
    }

    static long count(int[] used, java.util.List<Boolean> allowed,
                      java.util.List<long[]> choose, long rank) {
        int n = allowed.size()-1-used[0]-used[1]-used[2];
        long total = 0;
        for (int i = 0; i <= n; ++i) {
            if (!allowed.get(used[0]+i)) continue;
            for (int j = 0; j <= n-i; ++j) {
                if (!allowed.get(used[1]+j) || !allowed.get(used[2]+n-i-j)) continue;
                long a = choose.get(n)[i], b = choose.get(n-i)[j];
                if (a > (rank-total-1)/b) return rank;
                total += a*b;
            }
        }
        return total;
    }

    static long solve(long rank) {
        java.util.List<Boolean> allowed = new java.util.ArrayList<>();
        java.util.List<long[]> choose = new java.util.ArrayList<>();
        allowed.add(true);
        choose.add(new long[]{1});
        int[] used = new int[3];
        for (int length = 1; ; ++length) {
            allowed.add(valid(length));
            long[] row = new long[length+1], prev = choose.get(length-1);
            row[0] = row[length] = 1;
            for (int i = 1; i < length; ++i)
                row[i] = prev[i-1]+prev[i];
            choose.add(row);

            long size = count(used, allowed, choose, rank);
            if (rank > size) {
                rank -= size;
                continue;
            }
            long ans = 0;
            for (int pos = 0; pos < length; ++pos) {
                for (int d = 0; d < 3; ++d) {
                    ++used[d];
                    size = count(used, allowed, choose, rank);
                    if (rank <= size) {
                        ans = (10*ans+d+1)%MOD;
                        break;
                    }
                    rank -= size;
                    --used[d];
                }
            }
            return ans;
        }
    }

    public static void main(String[] args) {
        System.out.println(solve(111111111111222333L));
    }
}
