#include <fstream>
#include <iostream>
#include <string>

struct Sudoku {
    int grid[81]{}, rows[9]{}, cols[9]{}, boxes[9]{};

    void set(int pos, int digit) {
        int r = pos / 9, c = pos % 9;
        // Toggle the one bit that changes when placing or removing a digit.
        int bit = 1 << (digit ? digit : grid[pos]);
        rows[r] ^= bit;
        cols[c] ^= bit;
        boxes[r / 3 * 3 + c / 3] ^= bit;
        grid[pos] = digit;
    }

    bool solve() {
        int best = -1, choices = 0, count = 10;
        for (int pos = 0; pos < 81; ++pos) {
            if (grid[pos])
                continue;
            int r = pos / 9, c = pos % 9;
            int mask = 0x3fe & ~(rows[r] | cols[c] | boxes[r / 3 * 3 + c / 3]);
            if (!mask)
                return false;
            int size = __builtin_popcount(mask);
            if (size < count) {
                best = pos;
                choices = mask;
                count = size;
                if (size == 1)
                    break;
            }
        }
        if (best == -1)
            return true;
        for (; choices; choices &= choices - 1) {
            set(best, __builtin_ctz(choices));
            if (solve())
                return true;
            set(best, 0);
        }
        return false;
    }
};

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/96/in");
    int total = 0, pos = 0;
    Sudoku puzzle;
    std::string line;
    while (input >> line) {
        if (line == "Grid") {
            input >> line;
            continue;
        }
        if (line.size() != 9 || line.find_first_not_of("0123456789") != std::string::npos)
            return 1;
        for (char ch : line) {
            if (ch != '0')
                puzzle.set(pos, ch - '0');
            ++pos;
        }
        if (pos == 81) {
            if (!puzzle.solve())
                return 1;
            total += 100 * puzzle.grid[0] + 10 * puzzle.grid[1] + puzzle.grid[2];
            puzzle = {};
            pos = 0;
        }
    }
    if (!input.eof() || pos || !total)
        return 1;
    std::cout << total << '\n';
}
