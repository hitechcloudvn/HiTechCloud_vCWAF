#!/usr/bin/env python3

"""
HiTechCloud vCWAF - Deep Whitelabel Script v3
Multi-layered approach: binary patching + env vars + config files + nginx sub_filter
"""

import os
import sys
import json
import shutil
import subprocess
import tempfile
import argparse
import gzip
import tarfile
from pathlib import Path
from typing import Dict, List
from datetime import datetime

sys.path.insert(0, str(Path(__file__).parent))
from binary_patcher import BinaryPatcher


class DeepWhitelabel:
    """Deep whitelabel processor using multi-layered approach."""
    
    # Binary-safe replacements (same length or shorter)
    BINARY_REPLACEMENTS = {
        # Exact same length
        'git.in.chaitin.net': 'git.hitechcloud.vn',
        
        # Shorter (will be padded with null bytes)
        'SafeLine Waf Community Edition': 'HiTechCloud vCWAF',
        'SafeLine WAF Community Edition': 'HiTechCloud vCWAF',
        'mirrors.dev.in.chaitin.net': 'mirrors.hitechcloud.vn',
    }
    
    # Text file replacements (any length)
    TEXT_REPLACEMENTS = {
        # URLs
        'waf-ce.chaitin.cn': 'waf.hitechcloud.vn',
        'waf.chaitin.com': 'waf.hitechcloud.vn',
        'git.in.chaitin.net': 'git.hitechcloud.vn',
        'mirrors.dev.in.chaitin.net': 'mirrors.hitechcloud.vn',
        'api.chaitin.com': 'api.hitechcloud.vn',
        'api.chaitin.net': 'api.hitechcloud.vn',
        
        # Docker image names
        'chaitin/safeline-mgt': 'hitechcloudvn/vcwaf-mgt',
        'chaitin/safeline-detector': 'hitechcloudvn/vcwaf-detector',
        'chaitin/safeline-fvm': 'hitechcloudvn/vcwaf-fvm',
        'chaitin/safeline-luigi': 'hitechcloudvn/vcwaf-luigi',
        'chaitin/safeline-chaos': 'hitechcloudvn/vcwaf-chaos',
        'chaitin/safeline-tengine': 'hitechcloudvn/vcwaf-tengine',
        'chaitin/safeline-postgres': 'hitechcloudvn/vcwaf-postgres',
        'chaitin/safeline-redis': 'hitechcloudvn/vcwaf-redis',
        'chaitin/safeline': 'hitechcloudvn/vcwaf',
        
        # Product names
        'SafeLine Waf Community Edition': 'HiTechCloud vCWAF',
        'SafeLine WAF Community Edition': 'HiTechCloud vCWAF',
        'safeline-ce': 'hitechcloud-vcwaf',
        'safeline-2': 'hitechcloud-vcwaf',
        
        # Service names
        'safeline_ops': 'hitechcloud_ops',
        'safeline_fvm': 'hitechcloud_fvm',
        'safeline_mgt': 'hitechcloud_mgt',
        'safeline-detector': 'hitechcloud-detector',
        'safeline-luigi': 'hitechcloud-luigi',
        'safeline-chaos': 'hitechcloud-chaos',
        'safeline-tengine': 'hitechcloud-tengine',
        'safeline-fvm': 'hitechcloud-fvm',
        
        # Database names
        'safeline_ce': 'hitechcloud_vcwaf',
        
        # File paths
        '/opt/safeline': '/opt/hitechcloud',
        '/etc/safeline': '/etc/hitechcloud',
        '/safeline/': '/hitechcloud/',
        
        # Core branding
        'SafeLine': 'HiTechCloud',
        'SAFELINE': 'HITECHCLOUD',
        'safeline': 'hitechcloud',
        
        # Company branding
        'Chaitin': 'HiTechCloud',
        'CHAITIN': 'HITECHCLOUD',
        'chaitin': 'hitechcloud',
    }
    
    # Environment variable overrides for runtime branding
    ENV_OVERRIDES = {
        'SAFELINE_BRAND_NAME': 'HiTechCloud',
        'SAFELINE_PRODUCT_NAME': 'HiTechCloud vCWAF',
        'SAFELINE_COMPANY': 'HiTechCloud',
        'SAFELINE_DOMAIN': 'waf.hitechcloud.vn',
        'SAFELINE_API_DOMAIN': 'api.hitechcloud.vn',
        'SAFELINE_GIT_DOMAIN': 'git.hitechcloud.vn',
        'SAFELINE_MIRRORS_DOMAIN': 'mirrors.hitechcloud.vn',
        'SAFELINE_DOCKER_PREFIX': 'hitechcloudvn/vcwaf',
    }
    
    # Files to preserve (free IP data sources)
    PRESERVE_PATTERNS = [
        'GeoLite2-City.mmdb',
        'GeoLite2-Country.mmdb',
        'GeoLite2-ASN.mmdb',
        'GeoLite2',
        'MaxMind',
        'maxmind',
    ]
    
    def __init__(self, workspace, docker_exports):
        self.workspace = Path(workspace)
        self.docker_exports = Path(docker_exports)
        self.temp_dir = None
        
    def setup(self):
        self.temp_dir = Path(tempfile.mkdtemp(prefix='whitelabel_'))
        print(f"Working directory: {self.temp_dir}")
        
    def cleanup(self):
        if self.temp_dir and self.temp_dir.exists():
            shutil.rmtree(self.temp_dir)
            
    def should_preserve(self, file_path):
        for pattern in self.PRESERVE_PATTERNS:
            if pattern.lower() in file_path.lower():
                return True
        return False
    
    def extract_oci_image(self, image_name):
        image_path = self.docker_exports / f"{image_name}.tar"
        if not image_path.exists():
            print(f"Image not found: {image_path}")
            return None
        
        extract_path = self.temp_dir / image_name / 'oci'
        extract_path.mkdir(parents=True, exist_ok=True)
        
        cmd = ['tar', 'xf', str(image_path), '-C', str(extract_path)]
        result = subprocess.run(cmd, capture_output=True, text=True)
        
        if result.returncode != 0:
            print(f"Failed to extract {image_name}: {result.stderr}")
            return None
        
        return extract_path
    
    def get_image_layers(self, oci_path):
        manifest_path = oci_path / 'manifest.json'
        if not manifest_path.exists():
            return []
        
        with open(manifest_path, 'r') as f:
            manifest = json.load(f)
        
        if not manifest:
            return []
        
        return manifest[0].get('Layers', [])
    
    def extract_layers(self, oci_path, layers):
        merged_path = self.temp_dir / oci_path.parent.name / 'merged'
        merged_path.mkdir(parents=True, exist_ok=True)
        
        for layer_digest in layers:
            layer_path = oci_path / layer_digest
            if not layer_path.exists():
                continue
            
            try:
                with gzip.open(str(layer_path), 'rb') as gz:
                    with tarfile.open(fileobj=gz) as tar:
                        tar.extractall(path=str(merged_path), filter='data')
            except Exception:
                try:
                    with tarfile.open(str(layer_path)) as tar:
                        tar.extractall(path=str(merged_path), filter='data')
                except Exception:
                    pass
        
        return merged_path
    
    def find_binaries(self, extract_path):
        binaries = []
        for root, dirs, files in os.walk(str(extract_path)):
            root_path = Path(root)
            for file in files:
                file_path = root_path / file
                if self.should_preserve(str(file_path)):
                    continue
                if self.is_binary(file_path):
                    binaries.append(file_path)
        return binaries
    
    def is_binary(self, file_path):
        try:
            if file_path.suffix in ['.so', '.so.1', '.dll', '.exe', '.bin', '.dat']:
                return True
            
            with open(str(file_path), 'rb') as f:
                header = f.read(16)
            
            if len(header) < 4:
                return False
            
            if header[:4] == b'\x7fELF':
                return True
            if header[:2] == b'MZ':
                return True
            
            return False
        except Exception:
            return False
    
    def patch_binary(self, binary_path):
        try:
            patcher = BinaryPatcher(str(binary_path), backup=False)
            patcher.load()
            
            total_replacements = 0
            for old, new in self.BINARY_REPLACEMENTS.items():
                count = patcher.replace_string(old, new)
                if count > 0:
                    total_replacements += count
            
            if total_replacements == 0:
                return False
            
            patcher.save()
            return True
        except Exception:
            return False
    
    def patch_text_files(self, extract_path):
        patched_count = 0
        for root, dirs, files in os.walk(str(extract_path)):
            root_path = Path(root)
            for file in files:
                file_path = root_path / file
                if self.should_preserve(str(file_path)):
                    continue
                if self.is_text_file(file_path):
                    try:
                        with open(str(file_path), 'r', encoding='utf-8', errors='ignore') as f:
                            content = f.read()
                        
                        modified = False
                        for old, new in self.TEXT_REPLACEMENTS.items():
                            if old in content:
                                content = content.replace(old, new)
                                modified = True
                        
                        if modified:
                            with open(str(file_path), 'w', encoding='utf-8') as f:
                                f.write(content)
                            patched_count += 1
                    except Exception:
                        pass
        return patched_count
    
    def is_text_file(self, file_path):
        try:
            text_extensions = {'.txt', '.md', '.yml', '.yaml', '.json', '.xml', '.html', '.css', 
                             '.js', '.ts', '.py', '.sh', '.bash', '.conf', '.cfg', '.ini', 
                             '.properties', '.env', '.toml', '.sql', '.csv', '.log',
                             '.service', '.socket', '.timer', '.mount', '.path'}
            
            if file_path.suffix.lower() in text_extensions:
                return True
            
            if file_path.name in ['Dockerfile', 'Makefile', 'nginx.conf', 'resolv.conf', 'nsswitch.conf']:
                return True
            
            with open(str(file_path), 'rb') as f:
                chunk = f.read(8192)
            
            if b'\x00' in chunk:
                return False
            
            try:
                chunk.decode('utf-8')
                return True
            except UnicodeDecodeError:
                return False
        except Exception:
            return False
    
    def create_env_file(self, merged_path):
        """Create environment file for runtime branding."""
        env_content = "# HiTechCloud vCWAF Environment Overrides\n"
        for key, value in self.ENV_OVERRIDES.items():
            env_content += f"{key}={value}\n"
        
        env_path = merged_path / 'opt' / 'hitechcloud' / 'branding.env'
        env_path.parent.mkdir(parents=True, exist_ok=True)
        
        with open(str(env_path), 'w') as f:
            f.write(env_content)
        
        return env_path
    
    def process_image(self, image_name):
        print(f"\n{'='*60}")
        print(f"Processing: {image_name}")
        print('='*60)
        
        result = {
            'image': image_name,
            'binaries_found': 0,
            'binaries_patched': 0,
            'text_files_patched': 0,
            'errors': []
        }
        
        oci_path = self.extract_oci_image(image_name)
        if not oci_path:
            result['errors'].append('Failed to extract OCI image')
            return result
        
        layers = self.get_image_layers(oci_path)
        print(f"Found {len(layers)} layers")
        
        merged_path = self.extract_layers(oci_path, layers)
        
        # Find and patch binaries
        binaries = self.find_binaries(merged_path)
        result['binaries_found'] = len(binaries)
        print(f"Found {len(binaries)} binary files")
        
        for binary in binaries:
            if self.patch_binary(binary):
                result['binaries_patched'] += 1
                print(f"  Patched binary: {binary.relative_to(merged_path)}")
        
        # Patch text files
        result['text_files_patched'] = self.patch_text_files(merged_path)
        print(f"Patched {result['text_files_patched']} text files")
        
        # Create environment file for runtime branding
        env_path = self.create_env_file(merged_path)
        print(f"Created branding environment file: {env_path.relative_to(merged_path)}")
        
        # Repack image
        print("Repacking image...")
        output_path = self.workspace / 'whitelabel' / 'images' / f"{image_name}-whitelabeled.tar"
        output_path.parent.mkdir(parents=True, exist_ok=True)
        
        cmd = ['tar', 'cf', str(output_path), '-C', str(merged_path), '.']
        result_subprocess = subprocess.run(cmd, capture_output=True, text=True)
        
        if result_subprocess.returncode == 0:
            size_mb = output_path.stat().st_size / (1024 * 1024)
            print(f"Created patched image: {output_path} ({size_mb:.1f} MB)")
        else:
            result['errors'].append(f'Failed to create patched image')
        
        return result
    
    def process_all_images(self):
        print("\n" + "="*80)
        print("HiTechCloud vCWAF - Deep Whitelabel Processing")
        print("="*80)
        print(f"Start time: {datetime.now()}")
        
        images = ['mgt', 'detector', 'fvm', 'luigi', 'chaos', 'tengine', 'postgres']
        results = {}
        
        for image in images:
            results[image] = self.process_image(image)
        
        # Print summary
        print("\n" + "="*80)
        print("Processing Summary")
        print("="*80)
        
        total_binaries = 0
        total_patched = 0
        total_text = 0
        
        for image, result in results.items():
            print(f"\n{image}:")
            print(f"  Binaries found: {result['binaries_found']}")
            print(f"  Binaries patched: {result['binaries_patched']}")
            print(f"  Text files patched: {result['text_files_patched']}")
            
            if result['errors']:
                print(f"  Errors: {len(result['errors'])}")
            
            total_binaries += result['binaries_found']
            total_patched += result['binaries_patched']
            total_text += result['text_files_patched']
        
        print(f"\nTotal:")
        print(f"  Binaries found: {total_binaries}")
        print(f"  Binaries patched: {total_patched}")
        print(f"  Text files patched: {total_text}")
        
        print(f"\nEnd time: {datetime.now()}")
        
        return results


def main():
    parser = argparse.ArgumentParser(description='HiTechCloud vCWAF Deep Whitelabel')
    parser.add_argument('-w', '--workspace', required=True)
    parser.add_argument('-d', '--docker-exports', required=True)
    parser.add_argument('-o', '--output')
    
    args = parser.parse_args()
    
    processor = DeepWhitelabel(args.workspace, args.docker_exports)
    
    try:
        processor.setup()
        results = processor.process_all_images()
        
        if args.output:
            output_path = Path(args.output)
            output_path.mkdir(parents=True, exist_ok=True)
            with open(output_path / 'whitelabel_results.json', 'w') as f:
                json.dump(results, f, indent=2)
        
        has_errors = any(r['errors'] for r in results.values())
        sys.exit(1 if has_errors else 0)
    finally:
        processor.cleanup()


if __name__ == '__main__':
    main()
