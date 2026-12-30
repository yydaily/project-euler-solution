class Solver {
    static long gcd(long a, long b) {
        while (b != 0) {
            long r = a%b;
            a = b;
            b = r;
        }
        return a;
    }


    static long solve(int n) {
        int[] x = new int[n], y = new int[n];
        long state = 290797;
        for (int i = 0; i < n; ++i) {
            state = state*state % 50515093;
            x[i] = (int)(state%2000)-1000;
            state = state*state % 50515093;
            y[i] = (int)(state%2000)-1000;
        }
        // Each direction stores four times the line count plus 0, 1 or 2 hits.
        short[] groups = new short[1 << 23];
        int[] touched = new int[n];
        boolean[] duplicate = new boolean[n];
        long lines = 0, total = 0;
        for (int i = 0; i < n; ++i) {
            int size = 0;
            for (int j = 0; j < i; ++j) {
                if (duplicate[j]) continue;
                long dx = x[i]-x[j], dy = y[i]-y[j];
                long g = gcd(dx < 0 ? -dx : dx, dy < 0 ? -dy : dy);
                if (g == 0) {
                    duplicate[i] = true;
                    break;
                }
                if (dx < 0 || (dx == 0 && dy < 0)) g = -g;
                int direction = (int)(dx/g*4096 + dy/g + 2048);
                int hits = groups[direction]%4;
                if (hits == 0) touched[size++] = direction;
                if (hits < 2) ++groups[direction];
            }
            for (int j = 0; j < size; ++j) {
                int direction = touched[j];
                int count = groups[direction]/4, hits = groups[direction]%4;
                // Exactly one earlier point means a new line.
                if (!duplicate[i] && hits == 1) {
                    total += 2*(lines-count);
                    ++lines;
                    ++count;
                }
                groups[direction] = (short)(4*count);
            }
        }
        return total;
    }

    public static void main(String[] args) {
        System.out.println(solve(2500));
    }
}
