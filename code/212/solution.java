import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;

class Solver {
    record Box(int x, int y, int z, int x1, int y1, int z1) {}

    static long volume(List<Box> boxes) {
        long total = 0;
        List<Box> overlaps = new ArrayList<>();
        for (int i = 0; i < boxes.size(); i++) {
            Box a = boxes.get(i);
            overlaps.clear();
            // Count only the part not covered by any later box.
            for (int j = i + 1; j < boxes.size(); j++) {
                Box b = boxes.get(j);
                if (b.x >= a.x1) break;
                if (b.y >= a.y1 || b.y1 <= a.y || b.z >= a.z1 || b.z1 <= a.z) continue;
                // b.x >= a.x, so the intersections remain sorted by their left edge.
                overlaps.add(new Box(b.x, Math.max(a.y, b.y), Math.max(a.z, b.z),
                    Math.min(a.x1, b.x1), Math.min(a.y1, b.y1), Math.min(a.z1, b.z1)));
            }
            total += (long) (a.x1 - a.x) * (a.y1 - a.y) * (a.z1 - a.z) - volume(overlaps);
        }
        return total;
    }

    public static void main(String[] args) {
        int count = 50_000;
        int[] s = new int[6 * count + 1];
        for (int k = 1; k <= 6 * count; k++) {
            if (k <= 55)
                s[k] = (int) ((100003 - 200003 * k + 300007L * k * k * k) % 1_000_000);
            else
                s[k] = (s[k - 24] + s[k - 55]) % 1_000_000;
        }
        // Clip each box to disjoint 800-by-800 cells in the yz-plane.
        final int width = 800;
        final int side = (10000 + 399 + width - 1) / width;
        List<List<Box>> cells = new ArrayList<>();
        for (int i = 0; i < side * side; i++) cells.add(new ArrayList<>());
        for (int i = 1; i <= 6 * count; i += 6) {
            int x = s[i] % 10000, y = s[i + 1] % 10000, z = s[i + 2] % 10000;
            int x1 = x + 1 + s[i + 3] % 399;
            int y1 = y + 1 + s[i + 4] % 399;
            int z1 = z + 1 + s[i + 5] % 399;
            for (int j = y / width * width; j < y1; j += width) {
                for (int k = z / width * width; k < z1; k += width) {
                    cells.get(j / width * side + k / width).add(new Box(
                        x, Math.max(y, j), Math.max(z, k),
                        x1, Math.min(y1, j + width), Math.min(z1, k + width)));
                }
            }
        }
        long total = 0;
        for (List<Box> cell : cells) {
            cell.sort(Comparator.comparingInt(Box::x));
            total += volume(cell);
        }
        System.out.println(total);
    }
}
