class Solver {
    static boolean possible(long x, long target) {
        if (x <= target) return x == target;
        for (long scale = 10; scale <= x; scale *= 10) {
            long prefix = x / scale, suffix = x % scale;
            if (suffix > target) break;
            if (prefix + suffix >= target && possible(prefix, target - suffix))
                return true;
        }
        return false;
    }

    static long solve(long limit) {
        long total = 0;
        for (long start = 9; start <= limit; start += 9) {
            for (long root = start; root <= start + 1 && root <= limit; ++root) {
                if (possible(root * root, root)) total += root * root;
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(1000000));
    }
}
