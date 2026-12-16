class Solver {
    private static long triangular(long n) {
        return n * (n + 1) / 2;
    }

    public static void main(String[] args) {
        final long target = 2_000_000;
        long area = 0, best = target;
        for (int width = 1; ; width++) {
            long factor = triangular(width);
            if (factor * factor >= target + best)
                break;
            // Find the first height whose rectangle count reaches the target.
            int low = width, high = width;
            while (factor * triangular(high) < target)
                high *= 2;
            while (low < high) {
                int mid = (low + high) / 2;
                if (factor * triangular(mid) < target)
                    low = mid + 1;
                else
                    high = mid;
            }
            for (int height = Math.max(width, low - 1); height <= low; height++) {
                long error = Math.abs(factor * triangular(height) - target);
                if (error < best) {
                    best = error;
                    area = width * height;
                }
            }
        }
        System.out.println(area);
    }
}
