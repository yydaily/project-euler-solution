class Solver {
    private static String ring(int[] inner) {
        boolean[] used = new boolean[11];
        StringBuilder result = new StringBuilder();
        for (int i = 0; i < 5; i++) {
            int a = inner[i], b = inner[(i + 1) % 5];
            int outer = 14 - a - b;
            if (outer < 6 || outer > 10 || used[outer])
                return "";
            used[outer] = true;
            result.append(outer).append(a).append(b);
        }
        return result.toString();
    }

    public static void main(String[] args) {
        // With minimum outer node 6, every line sums to 14.
        // The larger orientation starts with 6,5,3.
        int[] tail = {1, 2, 4};
        String best = "";
        for (int x : tail) {
            for (int y : tail) {
                if (x == y)
                    continue;
                int z = 1 + 2 + 4 - x - y;
                String candidate = ring(new int[]{5, 3, x, y, z});
                if (candidate.compareTo(best) > 0)
                    best = candidate;
            }
        }
        System.out.println(best);
    }
}
