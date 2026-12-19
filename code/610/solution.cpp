#include <iostream>
#include <vector>
#include <iomanip>
#include <unordered_map>
#include <string>

std::string roman(int n) {
    std::string symbols = "IVXLCDM", text = "";
    int place = 100;
    for (int i = 4; i >= 0; i -= 2) {
        int digit = n/place%10;
        char one = symbols[i], five = symbols[i+1];
        if (digit == 4 || digit == 9) {
            text += one;
            text += digit == 4 ? five : symbols[i+2];
        } else {
            if (digit >= 5) text += five;
            for (int j = 0; j < digit%5; ++j) text += one;
        }
        place /= 10;
    }
    return text;
}

double solve() {
    std::unordered_map<std::string, double> expect;
    // Every valid one-letter extension has a larger value.
    for (int n = 999; n >= 0; --n) {
        std::string s = roman(n);
        double sum = n, weight = 1;
        for (char c : std::string("IVXLCDM")) {
            auto it = expect.find(s+c);
            if (it != expect.end()) {
                sum += 7*it->second;
                weight += 7;
            }
        }
        expect[s] = sum/weight;
    }
    return expect[""] + 7000.0/43;
}

int main() {
    std::cout << std::fixed << std::setprecision(8) << solve() << '\n';
}
