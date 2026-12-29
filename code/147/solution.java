class Solver {
    static int rectangles(int width, int height) {
        int count = width * (width + 1) * height * (height + 1) / 4;
        int m = Math.min(width, height), M = Math.max(width, height);
        // Sum all tilted sizes, correcting for the m odd numerators.
        return count + m * ((2 * M - m) * (4 * m * m - 1) - 3) / 6;
    }

    public static void main(String[] args) {
        int total = 0;
        for (int w = 1; w <= 47; w++)
            for (int h = 1; h <= 43; h++)
                total += rectangles(w, h);
        System.out.println(total);
    }
}
