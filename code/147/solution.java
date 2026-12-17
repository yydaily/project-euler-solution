class Solver {
    static int rectangles(int width, int height) {
        int count = width * (width + 1) * height * (height + 1) / 4;
        // In doubled coordinates a tilted rectangle has a square bounding box.
        for (int s = 2; s <= 2 * Math.min(width, height); s++) {
            int positions = (2 * width - s + 1) * (2 * height - s + 1);
            count += (s - 1) * positions / 2;
        }
        return count;
    }

    public static void main(String[] args) {
        int total = 0;
        for (int w = 1; w <= 47; w++)
            for (int h = 1; h <= 43; h++)
                total += rectangles(w, h);
        System.out.println(total);
    }
}
