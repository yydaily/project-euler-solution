import java.util.ArrayDeque;

class Solver {
    record Corner(double x, double y) {}

    static double side(double x, double y) {
        return 2 * (1 - x * y) / (Math.sqrt((x - y) * (x - y) + 4) + x + y);
    }

    static double smallest(double x, double y, int left, int below) {
        double s = side(x, y), result = s;
        if (left > 0) result = Math.min(result, smallest(x + s, y, left - 1, below));
        if (below > 0) result = Math.min(result, smallest(x, y + s, left, below - 1));
        return result;
    }

    static int rankOfLast(int left, int below) {
        double cutoff = smallest(1, 0, left, below);
        double limit = 1 / (cutoff * cutoff);
        int count = 0;
        ArrayDeque<Corner> stack = new ArrayDeque<>();
        stack.push(new Corner(1, 0));
        while (!stack.isEmpty()) {
            Corner corner = stack.pop();
            double x = corner.x(), y = corner.y();
            double s = side(x, y);
            if (s < cutoff) continue;
            ++count;
            // Visit the upper branch first so the long bottom row stays off the stack.
            stack.push(new Corner(x + s, y));
            stack.push(new Corner(x, y + s));
        }
        return count;
    }

    public static void main(String[] args) {
        System.out.println(rankOfLast(3, 3));
    }
}
