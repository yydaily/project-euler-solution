import java.nio.file.*;
import java.util.*;
import java.util.regex.*;

class Solver {
    static class Run {
        int a, b;
        List<Integer> cells = new ArrayList<>();
        List<int[]> options = new ArrayList<>();

        void prepare() {
            for (int mask = 2; mask < 1024; mask += 2) {
                if (Integer.bitCount(mask) != cells.size()) continue;
                int sum = 0;
                for (int d = 1; d <= 9; d++)
                    if ((mask & (1 << d)) != 0) sum += d;
                int h = sum / 10, l = sum % 10;
                if ((a == 10) == (h == 0) && (a == b) == (h == l))
                    options.add(new int[]{mask, 1 << h, 1 << l});
            }
        }
    }

    static boolean unique(int[] m, List<Integer> cells) {
        int used = 0;
        for (int i : cells) {
            if (m[i] == 0) return false;
            if (Integer.bitCount(m[i]) == 1) {
                if ((used & m[i]) != 0) return false;
                used |= m[i];
            }
        }
        for (int i : cells)
            if (Integer.bitCount(m[i]) > 1) m[i] &= ~used;
        return true;
    }

    static long search(int[] m, List<Run> runs) {
        while (true) {
            int[] before = m.clone();
            if (!unique(m, Arrays.asList(0,1,2,3,4,5,6,7,8,9))) return -1;
            for (Run r : runs) {
                if (!unique(m, r.cells)) return -1;
                int high = 0, low = 0, digits = 0;
                for (int[] opt : r.options) {
                    if ((m[r.a] & opt[1]) == 0 || (m[r.b] & opt[2]) == 0) continue;
                    boolean ok = true;
                    for (int i : r.cells)
                        if ((m[i] & opt[0]) == 0) ok = false;
                    if (ok) {
                        digits |= opt[0];
                        high |= opt[1];
                        low |= opt[2];
                    }
                }
                if (digits == 0) return -1;
                m[r.a] &= high;
                m[r.b] &= low;
                for (int i : r.cells) m[i] &= digits;
            }
            if (Arrays.equals(m, before)) break;
        }
        int best = -1;
        for (int i = 0; i < m.length; i++)
            if (Integer.bitCount(m[i]) != 1 &&
                (best < 0 || Integer.bitCount(m[i]) < Integer.bitCount(m[best]))) best = i;
        if (best < 0) {
            long value = 0;
            for (int j = 0; j < 10; j++) value = value * 10 + Integer.numberOfTrailingZeros(m[j]);
            return value;
        }
        for (int x = m[best]; x != 0; x &= x - 1) {
            int[] next = m.clone();
            next[best] = x & -x;
            long result = search(next, runs);
            if (result >= 0) return result;
        }
        return -1;
    }

    static long solve(String line) {
        int width = line.charAt(0) - '0';
        List<String> grid = new ArrayList<>();
        Matcher cells = Pattern.compile("\\([^)]+\\)|[A-Z]").matcher(line);
        while (cells.find()) grid.add(cells.group());
        int[] id = new int[grid.size()];
        Arrays.fill(id, -1);
        int size = 11;
        for (int i = 0; i < grid.size(); i++) {
            char c = grid.get(i).charAt(0);
            if (c == 'O') id[i] = size++;
            if (c >= 'A' && c <= 'J') id[i] = c - 'A';
        }
        int[] m = new int[size];
        Arrays.fill(m, 1023);
        m[10] = 1; // Implicit tens digit of a single-letter sum.
        for (int i : id) if (i >= 0) m[i] &= 1022;
        List<Run> runs = new ArrayList<>();
        Pattern clue = Pattern.compile("[hv][A-J]+");
        for (int i = 0; i < grid.size(); i++) {
            Matcher it = clue.matcher(grid.get(i));
            while (it.find()) {
                String s = it.group();
                Run r = new Run();
                r.a = s.length() == 2 ? 10 : s.charAt(1) - 'A';
                r.b = s.charAt(s.length() - 1) - 'A';
                int step = s.charAt(0) == 'h' ? 1 : width;
                for (int j = i + step; j < id.length && id[j] >= 0; j += step)
                    r.cells.add(id[j]);
                r.prepare();
                runs.add(r);
            }
        }
        return search(m, runs);
    }

    public static void main(String[] args) throws Exception {
        long sum = 0;
        for (String line : Files.readAllLines(Paths.get("0424_kakuro200.txt"))) {
            long value = solve(line);
            if (value < 0) throw new IllegalArgumentException(line);
            sum += value;
        }
        System.out.println(sum);
    }
}
