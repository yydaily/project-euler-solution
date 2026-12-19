class Solver {
    static long solve(int target, int bound) {
        java.util.List<Long> sides = new java.util.ArrayList<>();
        sides.add(1L);
        for (int p : new int[]{2, 3, 5, 7, 11, 13, 17, 19, 23}) {
            for (int i = 0; i < sides.size(); ++i) {
                long a = sides.get(i)*p;
                if (10*a <= 11*bound) sides.add(a);
            }
        }
        java.util.Collections.sort(sides);
        long[] best = new long[target+1];
        long[] areas = new long[1024];
        int size = sides.size();
        for (long hi = bound; hi > 0; hi = hi*10/11) {
            long lo = hi*10/11;
            int count = 0;
            // Count only products in (lo^2, hi^2] to bound working memory.
            for (int i = 0; i < size; ++i) {
                long a = sides.get(i);
                if (a > hi) break;
                if (11*a <= 10*lo) continue;
                for (int j = i; j < size; ++j) {
                    long b = sides.get(j);
                    if (10*b > 11*a || a*b > hi*hi) break;
                    if (a*b <= lo*lo) continue;
                    if (count == areas.length) areas = java.util.Arrays.copyOf(areas, 2*count);
                    areas[count++] = a*b;
                }
            }
            java.util.Arrays.sort(areas, 0, count);
            for (int i = count-1; i >= 0; ) {
                int end = i;
                while (i >= 0 && areas[i] == areas[end]) --i;
                int k = end-i;
                if (k <= target) best[k] = areas[end];
            }
        }
        long total = 0;
        for (int k = 2; k <= target; k++) {
            if (best[k] == 0) throw new IllegalStateException("increase bound");
            total += best[k];
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(100, 50000000));
    }
}
