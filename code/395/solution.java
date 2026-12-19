class Solver {
    record Node(double x, double u, double v) {}

    static double support(double a, double b) {
        var level = new java.util.ArrayList<Node>();
        level.add(new Node(0, a, b));
        double best = 0;
        while (!level.isEmpty()) {
            var children = new java.util.ArrayList<Node>();
            for (Node node : level) {
                double x = node.x, u = node.u, v = node.v;
                // Even the most distant descendant lies within ten side lengths.
                if (x + 10 * Math.hypot(u, v) <= best + 1e-14) continue;
                double top = x - v;
                best = Math.max(best, Math.max(x, top) + Math.max(0.0, u));
                double p = 0.64 * u - 0.48 * v, q = 0.48 * u + 0.64 * v;
                children.add(new Node(top, p, q));
                children.add(new Node(top + p, u - p, v - q));
            }
            level = children;
        }
        return best;
    }

    public static void main(String[] args) {
        double width = support(1, 0) + support(-1, 0);
        double height = support(0, 1) + support(0, -1);
        System.out.printf(java.util.Locale.ROOT, "%.10f%n", width * height);
    }
}
