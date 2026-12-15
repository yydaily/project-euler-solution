#include <cmath>
#include <fstream>
#include <iostream>

bool isTriangle(long long value) {
    // If value = n(n+1)/2, then 8*value + 1 = (2n+1)^2.
    long long square = 8 * value + 1;
    long long root = std::sqrt(square);
    return root * root == square;
}

int main() {
    std::ifstream input("in");
    if (!input)
        input.open("code/42/in");
    if (!input) {
        std::cerr << "Cannot open in or code/42/in\n";
        return 1;
    }

    int count = 0;
    // Both the local list and the quoted CSV contain runs of uppercase letters.
    while (input) {
        long long value = 0;
        char letter;
        while (input.get(letter) && letter >= 'A' && letter <= 'Z')
            value += letter - 'A' + 1;
        if (value > 0 && isTriangle(value))
            ++count;
    }
    if (input.bad())
        return 1;
    std::cout << count << '\n';
}
