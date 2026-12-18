class Solver {
    static class Corner {
        double gain = 0, loss = 0, saving = 0;
        int width = 0, height = 0;
    }

    static Corner bestCorner(double ratio, int side) {
        int limit = Math.min(side, (int) (2 * ratio));
        Corner[] dp = new Corner[limit + 1];
        dp[0] = new Corner();
        Corner best = dp[0];
        for (int y = 1; y <= limit; ++y) {
            dp[y] = new Corner();
            for (int z = 0; z < y; ++z) {
                int dy = y - z;
                double mean = (y + z) / 2.0;
                double slope = ratio - mean;
                if (slope <= 0) break;
                // The gain is concave in dx. Test both adjacent integers.
                int x = (int) (dy * slope / Math.sqrt(mean * (2 * ratio - mean)));
                for (int dx = x; dx <= x + 1; ++dx) {
                    double saved = dx + dy - Math.hypot(dx, dy);
                    double gain = dp[z].gain + ratio * saved - mean * dx;
                    if (gain > dp[y].gain) {
                        dp[y].gain = gain;
                        dp[y].width = dp[z].width + dx;
                        dp[y].height = y;
                        dp[y].loss = dp[z].loss + mean * dx;
                        dp[y].saving = dp[z].saving + saved;
                    }
                }
            }
            if (dp[y].gain > best.gain) best = dp[y];
        }
        return best;
    }

    static double solve(int side) {
        double ratio = side / 4.0;
        while (true) {
            Corner c = bestCorner(ratio, side);
            if (2 * Math.max(c.width, c.height) > side) throw new IllegalStateException("Overlapping corners");
            double updated = (side * side - 4 * c.loss) / (4 * (side - c.saving));
            if (Math.abs(updated - ratio) < 1e-12) return updated;
            ratio = updated;
        }
    }

    public static void main(String[] args) {
        System.out.printf(java.util.Locale.ROOT, "%.8f%n", solve(500));
    }
}
