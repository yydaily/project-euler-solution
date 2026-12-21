#include <iostream>
#include <stdexcept>
#include <string>

using Word = unsigned long long;
constexpr Word A = 25214903917ULL, MASK = (1ULL << 48)-1;

bool matches(Word x, const int digits[], int radix) {
    for (int i = 1; i < 9; ++i) {
        x = (A*x+11) & MASK;
        if ((int)((x >> 16)%radix) != digits[i]%radix) return false;
    }
    return true;
}

Word state(const std::string& word) {
    int digits[9];
    for (int j = 0; j < 9; ++j) {
        char c = word[j];
        digits[j] = c >= 'a' ? c-'a' : c-'A'+26;
    }
    Word result = 0;
    int found = 0;
    for (Word low = 0; low < 65536; ++low) {
        Word first = ((Word)digits[0] << 16) + low;
        if (!matches(first, digits, 4)) continue;
        for (Word s = first; s <= MASK; s += 52*65536) {
            if (matches(s, digits, 52)) {
                result = s;
                ++found;
            }
        }
    }
    if (found != 1) throw std::logic_error("Expected one match");
    return result;
}

Word solve() {
    Word x = state("PuzzleOne"), target = state("LuckyText");
    Word steps = 0, a = A, b = 11;
    for (Word bit = 1; bit <= MASK; bit <<= 1) {
        if ((x^target) & bit) {
            x = (a*x+b) & MASK;
            steps += bit;
        }
        b = ((a+1)*b) & MASK;
        a = (a*a) & MASK;
    }
    return steps;
}

int main() {
    std::cout << solve() << '\n';
}
